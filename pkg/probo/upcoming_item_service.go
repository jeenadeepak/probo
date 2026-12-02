// Copyright (c) 2026 Probo Inc <hello@probo.com>.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package probo

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/iam"
	taskpkg "go.probo.inc/probo/pkg/task"
	"go.probo.inc/probo/pkg/validator"
)

const (
	// UpcomingItemsMaxCount is the most items one list returns. A longer
	// list is cut and flagged as capped.
	UpcomingItemsMaxCount = 500

	// upcomingItemsDefaultDays is how far the list looks ahead when the
	// caller sets no end.
	upcomingItemsDefaultDays = 90
)

var (
	ErrUpcomingItemAssigneeNotFound = errors.New("assignee not found")

	// upcomingItemListActions is the permission a caller needs on the
	// organization to see each kind of item: the list permission of the
	// records the items come from.
	upcomingItemListActions = map[UpcomingItemType]iam.Action{
		UpcomingItemTypeTaskDeadline:             taskpkg.ActionTaskList,
		UpcomingItemTypeEvidenceDue:              ActionInternalControlList,
		UpcomingItemTypeControlTestDue:           ActionInternalControlList,
		UpcomingItemTypeObligationDue:            ActionObligationList,
		UpcomingItemTypeFindingDue:               ActionFindingList,
		UpcomingItemTypeProcessingActivityReview: ActionProcessingActivityList,
		UpcomingItemTypeAiSystemReview:           ActionAiSystemList,
		UpcomingItemTypeDocumentApproval:         ActionDocumentVersionApprovalList,
		UpcomingItemTypeDocumentSignature:        ActionDocumentVersionSignatureList,
	}

	upcomingItemTypeOrder = UpcomingItemTypes()
)

type (
	UpcomingItemService struct {
		svc *Service
	}

	ListUpcomingItemsRequest struct {
		OrganizationID gid.GID
		AssigneeID     gid.GID
		// Types narrows the list to these kinds. Empty means every kind.
		Types []UpcomingItemType
		// VisibleTypes are the kinds the caller may see. Other kinds are
		// never loaded.
		VisibleTypes []UpcomingItemType
		// From is the start of the window. Nil keeps every overdue item.
		From *time.Time
		// To is the exclusive end of the window. Nil ends it 90 days after
		// From, or after now when From is unset or in the past.
		To *time.Time
	}

	// UpcomingItem is a dated item of one member: a due date, a review date,
	// or a request waiting for the member's decision.
	UpcomingItem struct {
		Type     UpcomingItemType
		Date     time.Time
		Title    string
		Status   *string
		RecordID gid.GID
		// Record is the record the item comes from: a *coredata.Task,
		// *coredata.InternalControl, *coredata.Obligation, *coredata.Finding,
		// *coredata.ProcessingActivity, *coredata.AiSystem or
		// *coredata.Document.
		Record any
	}

	UpcomingItems struct {
		Items  []*UpcomingItem
		Capped bool
	}
)

func (r *ListUpcomingItemsRequest) Validate() error {
	v := validator.New()

	v.Check(r.OrganizationID, "organization_id", validator.Required(), validator.GID(coredata.OrganizationEntityType))
	v.Check(r.AssigneeID, "assignee_id", validator.Required(), validator.GID(coredata.MembershipProfileEntityType))
	v.CheckEach(
		r.Types,
		"types",
		func(index int, item any) {
			v.Check(item, fmt.Sprintf("types[%d]", index), validator.OneOfSlice(UpcomingItemTypes()))
		},
	)

	if r.From != nil {
		v.Check(r.To, "to", validator.After(*r.From))
	}

	return v.Error()
}

// ListableUpcomingItemTypes returns the kinds of items the principal may see
// in organizationID. Each kind needs the list permission of its records,
// checked as a dry run. When ownItems is true, the document approvals and
// signatures addressed to the principal are kept even without that
// permission, unless the OAuth2 token lacks its scope. Assumption failure
// fails the call.
func ListableUpcomingItemTypes(
	ctx context.Context,
	authorizer *iam.Authorizer,
	principal gid.GID,
	session *gid.GID,
	organizationID gid.GID,
	ownItems bool,
) ([]UpcomingItemType, error) {
	var (
		actions = make([]iam.Action, 0, len(upcomingItemListActions))
		items   = make([]iam.MultiAuthorizeItem, 0, len(upcomingItemListActions))
	)

	for _, itemType := range UpcomingItemTypes() {
		action := upcomingItemListActions[itemType]
		if slices.Contains(actions, action) {
			continue
		}

		actions = append(actions, action)
		items = append(
			items,
			iam.MultiAuthorizeItem{
				Resource: organizationID,
				Action:   action,
				DryRun:   true,
			},
		)
	}

	_, decisions, err := authorizer.AuthorizeMulti(
		ctx,
		iam.AuthorizeMultiParams{
			Principal: principal,
			Session:   session,
			Items:     items,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot resolve listable upcoming item types: %w", err)
	}

	var (
		allowed      = make(map[iam.Action]bool, len(actions))
		deniedByRole = make(map[iam.Action]bool, len(actions))
	)

	for i, decision := range decisions {
		if decision == nil {
			allowed[actions[i]] = true

			continue
		}

		if _, ok := errors.AsType[*iam.ErrAssumptionRequired](decision); ok {
			return nil, decision
		}

		if _, ok := errors.AsType[*iam.ErrInsufficientPermissions](decision); ok {
			deniedByRole[actions[i]] = true

			continue
		}

		if _, ok := errors.AsType[*iam.ErrInsufficientOAuth2Scope](decision); ok {
			continue
		}

		return nil, fmt.Errorf("cannot resolve listable upcoming item types: %w", decision)
	}

	itemTypes := make([]UpcomingItemType, 0, len(upcomingItemListActions))
	for _, itemType := range UpcomingItemTypes() {
		action := upcomingItemListActions[itemType]
		addressedToPrincipal := ownItems && itemType.IsWaitingForDecision()

		if allowed[action] || (addressedToPrincipal && deniedByRole[action]) {
			itemTypes = append(itemTypes, itemType)
		}
	}

	return itemTypes, nil
}

// List returns the dated items of one member, merged from every visible
// source. Requests waiting for the member's decision come first, then the
// rest by date. At most UpcomingItemsMaxCount items are returned.
func (s *UpcomingItemService) List(
	ctx context.Context,
	scope coredata.Scoper,
	req ListUpcomingItemsRequest,
) (*UpcomingItems, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	var (
		itemTypes = upcomingItemTypesToLoad(req.Types, req.VisibleTypes)
		to        = upcomingItemsWindowEnd(req.From, req.To, time.Now())
		items     []*UpcomingItem
	)

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			assignee := &coredata.MembershipProfile{}
			if err := assignee.LoadByID(ctx, conn, scope, req.AssigneeID); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return ErrUpcomingItemAssigneeNotFound
				}

				return fmt.Errorf("cannot load assignee profile: %w", err)
			}

			if assignee.OrganizationID != req.OrganizationID {
				return ErrUpcomingItemAssigneeNotFound
			}

			for _, itemType := range itemTypes {
				loaded, err := s.loadItems(ctx, conn, scope, req, itemType, to)
				if err != nil {
					return fmt.Errorf("cannot load %s items: %w", itemType, err)
				}

				items = append(items, loaded...)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return newUpcomingItems(items), nil
}

func (s *UpcomingItemService) loadItems(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	req ListUpcomingItemsRequest,
	itemType UpcomingItemType,
	to time.Time,
) ([]*UpcomingItem, error) {
	// One row past the cap tells whether the merged list was cut.
	limit := UpcomingItemsMaxCount + 1

	switch itemType {
	case UpcomingItemTypeTaskDeadline:
		var tasks coredata.Tasks
		if err := tasks.LoadOpenByAssignedToIDAndDeadlineRange(
			ctx,
			conn,
			scope,
			req.OrganizationID,
			req.AssigneeID,
			req.From,
			to,
			limit,
		); err != nil {
			return nil, fmt.Errorf("cannot load tasks: %w", err)
		}

		items := make([]*UpcomingItem, 0, len(tasks))
		for _, task := range tasks {
			items = append(
				items,
				&UpcomingItem{
					Type:     itemType,
					Date:     *task.Deadline,
					Title:    task.Name,
					Status:   new(task.State.String()),
					RecordID: task.ID,
					Record:   task,
				},
			)
		}

		return items, nil

	case UpcomingItemTypeEvidenceDue:
		var internalControls coredata.InternalControls
		if err := internalControls.LoadByOwnerIDAndNextEvidenceDueRange(
			ctx,
			conn,
			scope,
			req.OrganizationID,
			req.AssigneeID,
			req.From,
			to,
			limit,
		); err != nil {
			return nil, fmt.Errorf("cannot load internal controls: %w", err)
		}

		items := make([]*UpcomingItem, 0, len(internalControls))
		for _, internalControl := range internalControls {
			items = append(
				items,
				&UpcomingItem{
					Type:     itemType,
					Date:     *internalControl.NextEvidenceDue,
					Title:    internalControl.Name,
					Status:   new(internalControl.ImplementationStatus.String()),
					RecordID: internalControl.ID,
					Record:   internalControl,
				},
			)
		}

		return items, nil

	case UpcomingItemTypeControlTestDue:
		var internalControls coredata.InternalControls
		if err := internalControls.LoadByReviewerIDAndNextTestDueRange(
			ctx,
			conn,
			scope,
			req.OrganizationID,
			req.AssigneeID,
			req.From,
			to,
			limit,
		); err != nil {
			return nil, fmt.Errorf("cannot load internal controls: %w", err)
		}

		items := make([]*UpcomingItem, 0, len(internalControls))
		for _, internalControl := range internalControls {
			items = append(
				items,
				&UpcomingItem{
					Type:     itemType,
					Date:     *internalControl.NextTestDue,
					Title:    internalControl.Name,
					Status:   new(internalControl.ImplementationStatus.String()),
					RecordID: internalControl.ID,
					Record:   internalControl,
				},
			)
		}

		return items, nil

	case UpcomingItemTypeObligationDue:
		var obligations coredata.Obligations
		if err := obligations.LoadByOwnerIDAndDueDateRange(
			ctx,
			conn,
			scope,
			req.OrganizationID,
			req.AssigneeID,
			req.From,
			to,
			limit,
		); err != nil {
			return nil, fmt.Errorf("cannot load obligations: %w", err)
		}

		items := make([]*UpcomingItem, 0, len(obligations))
		for _, obligation := range obligations {
			items = append(
				items,
				&UpcomingItem{
					Type:     itemType,
					Date:     *obligation.DueDate,
					Title:    obligationTitle(obligation),
					Status:   new(obligation.Status.String()),
					RecordID: obligation.ID,
					Record:   obligation,
				},
			)
		}

		return items, nil

	case UpcomingItemTypeFindingDue:
		var findings coredata.Findings
		if err := findings.LoadOpenByOwnerIDAndDueDateRange(
			ctx,
			conn,
			scope,
			req.OrganizationID,
			req.AssigneeID,
			req.From,
			to,
			limit,
		); err != nil {
			return nil, fmt.Errorf("cannot load findings: %w", err)
		}

		items := make([]*UpcomingItem, 0, len(findings))
		for _, finding := range findings {
			items = append(
				items,
				&UpcomingItem{
					Type:     itemType,
					Date:     *finding.DueDate,
					Title:    finding.Title,
					Status:   new(finding.Status.String()),
					RecordID: finding.ID,
					Record:   finding,
				},
			)
		}

		return items, nil

	case UpcomingItemTypeProcessingActivityReview:
		var processingActivities coredata.ProcessingActivities
		if err := processingActivities.LoadByDataProtectionOfficerIDAndNextReviewDateRange(
			ctx,
			conn,
			scope,
			req.OrganizationID,
			req.AssigneeID,
			req.From,
			to,
			limit,
		); err != nil {
			return nil, fmt.Errorf("cannot load processing activities: %w", err)
		}

		items := make([]*UpcomingItem, 0, len(processingActivities))
		for _, processingActivity := range processingActivities {
			items = append(
				items,
				&UpcomingItem{
					Type:     itemType,
					Date:     *processingActivity.NextReviewDate,
					Title:    processingActivity.Name,
					RecordID: processingActivity.ID,
					Record:   processingActivity,
				},
			)
		}

		return items, nil

	case UpcomingItemTypeAiSystemReview:
		var aiSystems coredata.AiSystems
		if err := aiSystems.LoadNotDecommissionedByOwnerIDAndNextReviewDateRange(
			ctx,
			conn,
			scope,
			req.OrganizationID,
			req.AssigneeID,
			req.From,
			to,
			limit,
		); err != nil {
			return nil, fmt.Errorf("cannot load ai systems: %w", err)
		}

		items := make([]*UpcomingItem, 0, len(aiSystems))
		for _, aiSystem := range aiSystems {
			items = append(
				items,
				&UpcomingItem{
					Type:     itemType,
					Date:     *aiSystem.NextReviewDate,
					Title:    aiSystem.Name,
					Status:   new(aiSystem.Status.String()),
					RecordID: aiSystem.ID,
					Record:   aiSystem,
				},
			)
		}

		return items, nil

	case UpcomingItemTypeDocumentApproval:
		return s.loadDocumentApprovalItems(ctx, conn, scope, req, to, limit)

	case UpcomingItemTypeDocumentSignature:
		return s.loadDocumentSignatureItems(ctx, conn, scope, req, to, limit)
	}

	panic(fmt.Sprintf("unsupported upcoming item type: %s", itemType))
}

func (s *UpcomingItemService) loadDocumentApprovalItems(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	req ListUpcomingItemsRequest,
	to time.Time,
	limit int,
) ([]*UpcomingItem, error) {
	var decisions coredata.DocumentVersionApprovalDecisions
	if err := decisions.LoadPendingByApproverIDAndCreatedAtRange(
		ctx,
		conn,
		scope,
		req.OrganizationID,
		req.AssigneeID,
		req.From,
		to,
		limit,
	); err != nil {
		return nil, fmt.Errorf("cannot load approval decisions: %w", err)
	}

	if len(decisions) == 0 {
		return nil, nil
	}

	quorumIDs := make([]gid.GID, 0, len(decisions))
	for _, decision := range decisions {
		quorumIDs = append(quorumIDs, decision.QuorumID)
	}

	var quorums coredata.DocumentVersionApprovalQuorums
	if err := quorums.LoadByIDs(ctx, conn, scope, quorumIDs); err != nil {
		return nil, fmt.Errorf("cannot load approval quorums: %w", err)
	}

	versionIDByQuorumID := make(map[gid.GID]gid.GID, len(quorums))
	versionIDs := make([]gid.GID, 0, len(quorums))

	for _, quorum := range quorums {
		versionIDByQuorumID[quorum.ID] = quorum.VersionID
		versionIDs = append(versionIDs, quorum.VersionID)
	}

	documentByVersionID, err := loadDocumentsByVersionID(ctx, conn, scope, versionIDs)
	if err != nil {
		return nil, err
	}

	items := make([]*UpcomingItem, 0, len(decisions))
	for _, decision := range decisions {
		document := documentByVersionID[versionIDByQuorumID[decision.QuorumID]]

		items = append(
			items,
			&UpcomingItem{
				Type:     UpcomingItemTypeDocumentApproval,
				Date:     decision.CreatedAt,
				Title:    document.Title,
				Status:   new(decision.State.String()),
				RecordID: document.ID,
				Record:   document,
			},
		)
	}

	return items, nil
}

func (s *UpcomingItemService) loadDocumentSignatureItems(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	req ListUpcomingItemsRequest,
	to time.Time,
	limit int,
) ([]*UpcomingItem, error) {
	var signatures coredata.DocumentVersionSignatures
	if err := signatures.LoadRequestedBySignatoryIDAndRequestedAtRange(
		ctx,
		conn,
		scope,
		req.OrganizationID,
		req.AssigneeID,
		req.From,
		to,
		limit,
	); err != nil {
		return nil, fmt.Errorf("cannot load signatures: %w", err)
	}

	if len(signatures) == 0 {
		return nil, nil
	}

	versionIDs := make([]gid.GID, 0, len(signatures))
	for _, signature := range signatures {
		versionIDs = append(versionIDs, signature.DocumentVersionID)
	}

	documentByVersionID, err := loadDocumentsByVersionID(ctx, conn, scope, versionIDs)
	if err != nil {
		return nil, err
	}

	items := make([]*UpcomingItem, 0, len(signatures))
	for _, signature := range signatures {
		document := documentByVersionID[signature.DocumentVersionID]

		items = append(
			items,
			&UpcomingItem{
				Type:     UpcomingItemTypeDocumentSignature,
				Date:     signature.RequestedAt,
				Title:    document.Title,
				Status:   new(signature.State.String()),
				RecordID: document.ID,
				Record:   document,
			},
		)
	}

	return items, nil
}

func loadDocumentsByVersionID(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	versionIDs []gid.GID,
) (map[gid.GID]*coredata.Document, error) {
	var versions coredata.DocumentVersions
	if err := versions.LoadByIDs(ctx, conn, scope, versionIDs); err != nil {
		return nil, fmt.Errorf("cannot load document versions: %w", err)
	}

	documentIDs := make([]gid.GID, 0, len(versions))
	for _, version := range versions {
		documentIDs = append(documentIDs, version.DocumentID)
	}

	var documents coredata.Documents
	if err := documents.LoadByIDs(ctx, conn, scope, documentIDs); err != nil {
		return nil, fmt.Errorf("cannot load documents: %w", err)
	}

	documentByID := make(map[gid.GID]*coredata.Document, len(documents))
	for _, document := range documents {
		documentByID[document.ID] = document
	}

	documentByVersionID := make(map[gid.GID]*coredata.Document, len(versions))
	for _, version := range versions {
		documentByVersionID[version.ID] = documentByID[version.DocumentID]
	}

	return documentByVersionID, nil
}

// upcomingItemTypesToLoad keeps the requested kinds the caller may see, in
// the order of UpcomingItemTypes.
func upcomingItemTypesToLoad(
	requested []UpcomingItemType,
	visible []UpcomingItemType,
) []UpcomingItemType {
	itemTypes := make([]UpcomingItemType, 0, len(visible))

	for _, itemType := range UpcomingItemTypes() {
		if !slices.Contains(visible, itemType) {
			continue
		}

		if len(requested) > 0 && !slices.Contains(requested, itemType) {
			continue
		}

		itemTypes = append(itemTypes, itemType)
	}

	return itemTypes
}

// upcomingItemsWindowEnd returns the exclusive end of the window: to when
// set, otherwise 90 days after from, or after now when from is unset or in
// the past.
func upcomingItemsWindowEnd(from *time.Time, to *time.Time, now time.Time) time.Time {
	if to != nil {
		return *to
	}

	start := now
	if from != nil && from.After(now) {
		start = *from
	}

	return start.AddDate(0, 0, upcomingItemsDefaultDays)
}

// newUpcomingItems sorts the items, waiting requests first and then by date,
// and cuts the list at UpcomingItemsMaxCount.
func newUpcomingItems(items []*UpcomingItem) *UpcomingItems {
	slices.SortFunc(items, compareUpcomingItems)

	capped := len(items) > UpcomingItemsMaxCount
	if capped {
		items = items[:UpcomingItemsMaxCount]
	}

	if items == nil {
		items = []*UpcomingItem{}
	}

	return &UpcomingItems{
		Items:  items,
		Capped: capped,
	}
}

func compareUpcomingItems(a, b *UpcomingItem) int {
	return cmp.Or(
		compareWaitingForDecision(a.Type, b.Type),
		a.Date.Compare(b.Date),
		cmp.Compare(
			slices.Index(upcomingItemTypeOrder, a.Type),
			slices.Index(upcomingItemTypeOrder, b.Type),
		),
		strings.Compare(a.Title, b.Title),
		strings.Compare(a.RecordID.String(), b.RecordID.String()),
	)
}

func compareWaitingForDecision(a, b UpcomingItemType) int {
	switch {
	case a.IsWaitingForDecision() == b.IsWaitingForDecision():
		return 0
	case a.IsWaitingForDecision():
		return -1
	default:
		return 1
	}
}

// obligationTitle names an obligation, which has no title field, by its
// area, then its source, then the first line of its requirement.
func obligationTitle(obligation *coredata.Obligation) string {
	for _, value := range []*string{
		obligation.Area,
		obligation.Source,
		obligation.Requirement,
	} {
		if value == nil {
			continue
		}

		line, _, _ := strings.Cut(strings.TrimSpace(*value), "\n")
		if line = strings.TrimSpace(line); line != "" {
			return line
		}
	}

	return ""
}
