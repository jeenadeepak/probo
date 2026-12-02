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
	"context"
	"errors"
	"fmt"
	"time"

	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/validator"
)

type (
	DocumentApprovalSettingsService struct {
		svc *Service
	}

	UpdateDocumentApprovalSettingsRequest struct {
		OrganizationID    gid.GID
		BlockSelfApproval *bool
		RequireApproval   *bool
		MinimumApprovers  *int
	}

	// ErrApprovalRequired is returned when a publish would put a version out
	// without an approval quorum while the organization requires approval.
	ErrApprovalRequired struct{}

	// ErrNotEnoughApprovers is returned when an approval request lists fewer
	// approvers than the organization's minimum.
	ErrNotEnoughApprovers struct {
		Minimum int
	}

	// ErrSelfApprovalNotAllowed is returned when the member who requests an
	// approval is one of its approvers, or approves it, while the
	// organization blocks self-approval.
	ErrSelfApprovalNotAllowed struct{}
)

const (
	defaultDocumentApprovalMinimumApprovers = 1

	// The minimum number of approvers stays between these bounds. The upper
	// bound matches the most approvers a publish request can list.
	documentApprovalMinimumApproversLowerBound = 1
	documentApprovalMinimumApproversUpperBound = 100
)

func (e ErrApprovalRequired) Error() string {
	return "approval is required: publish with approvers"
}

func (e ErrNotEnoughApprovers) Error() string {
	if e.Minimum == 1 {
		return "at least 1 approver is required"
	}

	return fmt.Sprintf("at least %d approvers are required", e.Minimum)
}

func (e ErrSelfApprovalNotAllowed) Error() string {
	return "self-approval is not allowed: the member who requests approval cannot approve"
}

func (req *UpdateDocumentApprovalSettingsRequest) Validate() error {
	v := validator.New()

	v.Check(req.OrganizationID, "organization_id", validator.Required(), validator.GID(coredata.OrganizationEntityType))
	v.Check(
		req.MinimumApprovers,
		"minimum_approvers",
		validator.Min(documentApprovalMinimumApproversLowerBound),
		validator.Max(documentApprovalMinimumApproversUpperBound),
	)

	return v.Error()
}

func (s *DocumentApprovalSettingsService) Get(
	ctx context.Context,
	scope coredata.Scoper,
	organizationID gid.GID,
) (*coredata.DocumentApprovalSettings, error) {
	var settings *coredata.DocumentApprovalSettings

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			var err error

			settings, err = loadDocumentApprovalSettings(ctx, conn, scope, organizationID)

			return err
		},
	)
	if err != nil {
		return nil, err
	}

	return settings, nil
}

// Update changes the settings given in req and keeps the others. The first
// update of an organization starts from the defaults.
func (s *DocumentApprovalSettingsService) Update(
	ctx context.Context,
	scope coredata.Scoper,
	req UpdateDocumentApprovalSettingsRequest,
) (*coredata.DocumentApprovalSettings, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	var settings *coredata.DocumentApprovalSettings

	err := s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			var err error

			settings, err = loadDocumentApprovalSettings(ctx, tx, scope, req.OrganizationID)
			if err != nil {
				return err
			}

			now := time.Now()

			if settings.CreatedAt.IsZero() {
				settings.CreatedAt = now
			}

			if req.BlockSelfApproval != nil {
				settings.BlockSelfApproval = *req.BlockSelfApproval
			}

			if req.RequireApproval != nil {
				settings.RequireApproval = *req.RequireApproval
			}

			if req.MinimumApprovers != nil {
				settings.MinimumApprovers = *req.MinimumApprovers
			}

			settings.UpdatedAt = now

			if err := settings.Upsert(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot upsert document approval settings: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return settings, nil
}

// loadDocumentApprovalSettings returns the organization's settings, or the
// defaults when the organization has never saved any. The defaults leave
// every rule off.
func loadDocumentApprovalSettings(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	organizationID gid.GID,
) (*coredata.DocumentApprovalSettings, error) {
	settings := &coredata.DocumentApprovalSettings{}

	err := settings.LoadByOrganizationID(ctx, conn, scope, organizationID)
	if err != nil {
		if errors.Is(err, coredata.ErrResourceNotFound) {
			return &coredata.DocumentApprovalSettings{
				OrganizationID:    organizationID,
				BlockSelfApproval: false,
				RequireApproval:   false,
				MinimumApprovers:  defaultDocumentApprovalMinimumApprovers,
			}, nil
		}

		return nil, fmt.Errorf("cannot load document approval settings: %w", err)
	}

	return settings, nil
}

// ensureApprovalRequestAllowed checks an approval request against the
// organization's rules. requesterID is nil when the requester is unknown,
// and the self-approval check is then skipped.
func ensureApprovalRequestAllowed(
	settings *coredata.DocumentApprovalSettings,
	requesterID *gid.GID,
	approverIDs []gid.GID,
) error {
	approvers := gid.NewSet(approverIDs...)

	if len(approvers) < settings.MinimumApprovers {
		return &ErrNotEnoughApprovers{Minimum: settings.MinimumApprovers}
	}

	if settings.BlockSelfApproval && requesterID != nil && approvers.Contains(*requesterID) {
		return &ErrSelfApprovalNotAllowed{}
	}

	return nil
}

// ensureNotSelfApproval refuses an approval by the member who requested the
// quorum when the organization blocks self-approval. The settings are only
// read when the approver requested the quorum. A quorum whose requester is
// unknown is not checked.
func ensureNotSelfApproval(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	quorum *coredata.DocumentVersionApprovalQuorum,
	approverID gid.GID,
) error {
	if quorum.RequestedByID == nil || *quorum.RequestedByID != approverID {
		return nil
	}

	settings, err := loadDocumentApprovalSettings(ctx, conn, scope, quorum.OrganizationID)
	if err != nil {
		return err
	}

	if settings.BlockSelfApproval {
		return &ErrSelfApprovalNotAllowed{}
	}

	return nil
}
