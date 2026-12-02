// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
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
	"go.probo.inc/probo/pkg/page"
	"go.probo.inc/probo/pkg/validator"
)

type (
	RiskService struct {
		svc *Service
	}

	CreateRiskRequest struct {
		OrganizationID gid.GID
		Name           string
		Description    *string
		Category       string
		Note           *string
		IdentityID     *gid.GID
	}

	UpdateRiskRequest struct {
		ID          gid.GID
		Name        *string
		Description **string
		Category    *string
		Note        *string
		IdentityID  *gid.GID
	}
)

func (crr *CreateRiskRequest) Validate() error {
	v := validator.New()

	v.Check(crr.OrganizationID, "organization_id", validator.Required(), validator.GID(coredata.OrganizationEntityType))
	v.Check(crr.Name, "name", validator.Required(), validator.SafeTextNoNewLine(TitleMaxLength))
	v.Check(crr.Description, "description", validator.SafeText(ContentMaxLength))
	v.Check(crr.Category, "category", validator.Required(), validator.SafeText(TitleMaxLength))
	v.Check(crr.Note, "note", validator.SafeText(TitleMaxLength))
	v.Check(crr.IdentityID, "identity_id", validator.GID(coredata.IdentityEntityType))

	return v.Error()
}

func (urr *UpdateRiskRequest) Validate() error {
	v := validator.New()

	v.Check(urr.ID, "id", validator.Required(), validator.GID(coredata.RiskEntityType))
	v.Check(urr.Name, "name", validator.SafeTextNoNewLine(TitleMaxLength))
	v.Check(urr.Description, "description", validator.SafeText(ContentMaxLength))
	v.Check(urr.Category, "category", validator.SafeText(TitleMaxLength))
	v.Check(urr.Note, "note", validator.SafeText(TitleMaxLength))
	v.Check(urr.IdentityID, "identity_id", validator.GID(coredata.IdentityEntityType))

	return v.Error()
}

func (s RiskService) CountForInternalControlID(
	ctx context.Context, scope coredata.Scoper,
	internalControlID gid.GID,
	filter *coredata.RiskFilter,
) (int, error) {
	var count int

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) (err error) {
			risks := &coredata.Risks{}

			count, err = risks.CountByInternalControlID(ctx, conn, scope, internalControlID, filter)
			if err != nil {
				return fmt.Errorf("cannot count risks: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return 0, fmt.Errorf("cannot count risks: %w", err)
	}

	return count, nil
}

func (s RiskService) ListForInternalControlID(
	ctx context.Context, scope coredata.Scoper,
	internalControlID gid.GID,
	cursor *page.Cursor[coredata.RiskOrderField],
	filter *coredata.RiskFilter,
) (*page.Page[*coredata.Risk, coredata.RiskOrderField], error) {
	var risks coredata.Risks

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return risks.LoadByInternalControlID(ctx, conn, scope, internalControlID, cursor, filter)
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot list risks: %w", err)
	}

	return page.NewPage(risks, cursor), nil
}

func (s RiskService) CountForOrganizationID(
	ctx context.Context, scope coredata.Scoper,
	organizationID gid.GID,
	filter *coredata.RiskFilter,
) (int, error) {
	var count int

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) (err error) {
			risks := &coredata.Risks{}

			count, err = risks.CountByOrganizationID(ctx, conn, scope, organizationID, filter)
			if err != nil {
				return fmt.Errorf("cannot count risks: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return 0, fmt.Errorf("cannot count risks: %w", err)
	}

	return count, nil
}

func (s RiskService) ListForOrganizationID(
	ctx context.Context, scope coredata.Scoper,
	organizationID gid.GID,
	cursor *page.Cursor[coredata.RiskOrderField],
	filter *coredata.RiskFilter,
) (*page.Page[*coredata.Risk, coredata.RiskOrderField], error) {
	var risks coredata.Risks

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return risks.LoadByOrganizationID(
				ctx,
				conn,
				scope,
				organizationID,
				cursor,
				filter,
			)
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot list risks: %w", err)
	}

	return page.NewPage(risks, cursor), nil
}

func (s RiskService) CreateDocumentMapping(
	ctx context.Context, scope coredata.Scoper,
	riskID gid.GID,
	documentID gid.GID,
	identityID *gid.GID,
) (*coredata.Risk, *coredata.Document, error) {
	risk := &coredata.Risk{}
	document := &coredata.Document{}

	err := s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := risk.LoadByID(ctx, tx, scope, riskID); err != nil {
				return fmt.Errorf("cannot load risk: %w", err)
			}

			if err := document.LoadByID(ctx, tx, scope, documentID); err != nil {
				return fmt.Errorf("cannot load document: %w", err)
			}

			riskDocuments := &coredata.RiskDocuments{}

			documentIDs, err := riskDocuments.LoadDocumentIDsByRiskID(ctx, tx, scope, risk.ID)
			if err != nil {
				return fmt.Errorf("cannot load risk documents: %w", err)
			}

			now := time.Now()
			riskDocument := &coredata.RiskDocument{
				RiskID:         risk.ID,
				DocumentID:     document.ID,
				OrganizationID: risk.OrganizationID,
				CreatedAt:      now,
			}

			if err := riskDocument.Insert(ctx, tx, scope); err != nil {
				return err
			}

			change := coredata.RiskChangeInput{Documents: riskLinkChange(documentIDs, document.ID, true)}
			if err := insertRiskChange(ctx, tx, scope, risk, risk, change, identityID, now); err != nil {
				return fmt.Errorf("cannot record risk change: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, nil, fmt.Errorf("cannot create risk document mapping: %w", err)
	}

	return risk, document, nil
}

func (s RiskService) DeleteDocumentMapping(
	ctx context.Context, scope coredata.Scoper,
	riskID gid.GID,
	documentID gid.GID,
	identityID *gid.GID,
) (*coredata.Risk, *coredata.Document, error) {
	riskDocument := &coredata.RiskDocument{}
	risk := &coredata.Risk{}
	document := &coredata.Document{ID: documentID}

	err := s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := risk.LoadByID(ctx, tx, scope, riskID); err != nil {
				return fmt.Errorf("cannot load risk: %w", err)
			}

			if err := document.LoadByID(ctx, tx, scope, documentID); err != nil {
				if !errors.Is(err, coredata.ErrResourceNotFound) {
					return fmt.Errorf("cannot load document: %w", err)
				}
			}

			riskDocuments := &coredata.RiskDocuments{}

			documentIDs, err := riskDocuments.LoadDocumentIDsByRiskID(ctx, tx, scope, risk.ID)
			if err != nil {
				return fmt.Errorf("cannot load risk documents: %w", err)
			}

			if err := riskDocument.Delete(ctx, tx, scope, risk.ID, documentID); err != nil {
				return err
			}

			change := coredata.RiskChangeInput{Documents: riskLinkChange(documentIDs, documentID, false)}
			if err := insertRiskChange(ctx, tx, scope, risk, risk, change, identityID, time.Now()); err != nil {
				return fmt.Errorf("cannot record risk change: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, nil, fmt.Errorf("cannot delete risk document mapping: %w", err)
	}

	return risk, document, nil
}

func (s RiskService) CreateInternalControlMapping(
	ctx context.Context, scope coredata.Scoper,
	riskID gid.GID,
	internalControlID gid.GID,
	identityID *gid.GID,
) (*coredata.Risk, *coredata.InternalControl, error) {
	internalControl := &coredata.InternalControl{}
	risk := &coredata.Risk{}

	err := s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := risk.LoadByID(ctx, tx, scope, riskID); err != nil {
				return fmt.Errorf("cannot load risk: %w", err)
			}

			if err := internalControl.LoadByID(ctx, tx, scope, internalControlID); err != nil {
				return fmt.Errorf("cannot load internalControl: %w", err)
			}

			riskInternalControls := &coredata.RiskInternalControls{}

			internalControlIDs, err := riskInternalControls.LoadInternalControlIDsByRiskID(ctx, tx, scope, risk.ID)
			if err != nil {
				return fmt.Errorf("cannot load risk internal controls: %w", err)
			}

			now := time.Now()
			riskInternalControl := &coredata.RiskInternalControl{
				RiskID:            risk.ID,
				InternalControlID: internalControl.ID,
				OrganizationID:    risk.OrganizationID,
				CreatedAt:         now,
			}

			if err := riskInternalControl.Insert(ctx, tx, scope); err != nil {
				return err
			}

			change := coredata.RiskChangeInput{
				InternalControls: riskLinkChange(internalControlIDs, internalControl.ID, true),
			}
			if err := insertRiskChange(ctx, tx, scope, risk, risk, change, identityID, now); err != nil {
				return fmt.Errorf("cannot record risk change: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, nil, fmt.Errorf("cannot create risk internal control mapping: %w", err)
	}

	return risk, internalControl, nil
}

func (s RiskService) DeleteInternalControlMapping(
	ctx context.Context, scope coredata.Scoper,
	riskID gid.GID,
	internalControlID gid.GID,
	identityID *gid.GID,
) (*coredata.Risk, *coredata.InternalControl, error) {
	risk := &coredata.Risk{}
	internalControl := &coredata.InternalControl{}

	err := s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := risk.LoadByID(ctx, tx, scope, riskID); err != nil {
				return fmt.Errorf("cannot load risk: %w", err)
			}

			if err := internalControl.LoadByID(ctx, tx, scope, internalControlID); err != nil {
				return fmt.Errorf("cannot load internalControl: %w", err)
			}

			riskInternalControls := &coredata.RiskInternalControls{}

			internalControlIDs, err := riskInternalControls.LoadInternalControlIDsByRiskID(ctx, tx, scope, risk.ID)
			if err != nil {
				return fmt.Errorf("cannot load risk internal controls: %w", err)
			}

			now := time.Now()
			riskInternalControl := &coredata.RiskInternalControl{
				RiskID:            riskID,
				InternalControlID: internalControlID,
				OrganizationID:    risk.OrganizationID,
				CreatedAt:         now,
			}

			if err := riskInternalControl.Delete(ctx, tx, scope, risk.ID, internalControl.ID); err != nil {
				return err
			}

			change := coredata.RiskChangeInput{
				InternalControls: riskLinkChange(internalControlIDs, internalControl.ID, false),
			}
			if err := insertRiskChange(ctx, tx, scope, risk, risk, change, identityID, now); err != nil {
				return fmt.Errorf("cannot record risk change: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, nil, fmt.Errorf("cannot delete risk internal control mapping: %w", err)
	}

	return risk, internalControl, nil
}

func (s RiskService) CreateObligationMapping(
	ctx context.Context, scope coredata.Scoper,
	riskID gid.GID,
	obligationID gid.GID,
	identityID *gid.GID,
) (*coredata.Risk, *coredata.Obligation, error) {
	risk := &coredata.Risk{}
	obligation := &coredata.Obligation{}

	err := s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := risk.LoadByID(ctx, tx, scope, riskID); err != nil {
				return fmt.Errorf("cannot load risk: %w", err)
			}

			if err := obligation.LoadByID(ctx, tx, scope, obligationID); err != nil {
				return fmt.Errorf("cannot load obligation: %w", err)
			}

			riskObligations := &coredata.RiskObligations{}

			obligationIDs, err := riskObligations.LoadObligationIDsByRiskID(ctx, tx, scope, risk.ID)
			if err != nil {
				return fmt.Errorf("cannot load risk obligations: %w", err)
			}

			now := time.Now()
			riskObligation := &coredata.RiskObligation{
				RiskID:         risk.ID,
				ObligationID:   obligation.ID,
				OrganizationID: risk.OrganizationID,
				CreatedAt:      now,
			}

			if err := riskObligation.Insert(ctx, tx, scope); err != nil {
				return err
			}

			change := coredata.RiskChangeInput{Obligations: riskLinkChange(obligationIDs, obligation.ID, true)}
			if err := insertRiskChange(ctx, tx, scope, risk, risk, change, identityID, now); err != nil {
				return fmt.Errorf("cannot record risk change: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, nil, fmt.Errorf("cannot create risk obligation mapping: %w", err)
	}

	return risk, obligation, nil
}

func (s RiskService) DeleteObligationMapping(
	ctx context.Context, scope coredata.Scoper,
	riskID gid.GID,
	obligationID gid.GID,
	identityID *gid.GID,
) (*coredata.Risk, *coredata.Obligation, error) {
	riskObligation := &coredata.RiskObligation{}
	risk := &coredata.Risk{}
	obligation := &coredata.Obligation{}

	err := s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := risk.LoadByID(ctx, tx, scope, riskID); err != nil {
				return fmt.Errorf("cannot load risk: %w", err)
			}

			if err := obligation.LoadByID(ctx, tx, scope, obligationID); err != nil {
				return fmt.Errorf("cannot load obligation: %w", err)
			}

			riskObligations := &coredata.RiskObligations{}

			obligationIDs, err := riskObligations.LoadObligationIDsByRiskID(ctx, tx, scope, risk.ID)
			if err != nil {
				return fmt.Errorf("cannot load risk obligations: %w", err)
			}

			riskObligation.RiskID = risk.ID
			riskObligation.ObligationID = obligation.ID

			if err := riskObligation.Delete(ctx, tx, scope); err != nil {
				return err
			}

			change := coredata.RiskChangeInput{Obligations: riskLinkChange(obligationIDs, obligation.ID, false)}
			if err := insertRiskChange(ctx, tx, scope, risk, risk, change, identityID, time.Now()); err != nil {
				return fmt.Errorf("cannot record risk change: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, nil, fmt.Errorf("cannot delete risk obligation mapping: %w", err)
	}

	return risk, obligation, nil
}

func (s RiskService) Create(
	ctx context.Context, scope coredata.Scoper,
	req CreateRiskRequest,
) (*coredata.Risk, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	now := time.Now()
	organization := coredata.Organization{}

	risk := &coredata.Risk{
		ID:             gid.New(scope.GetTenantID(), coredata.RiskEntityType),
		OrganizationID: req.OrganizationID,
		Name:           req.Name,
		Description:    req.Description,
		Category:       req.Category,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if req.Note != nil {
		risk.Note = *req.Note
	}

	err := s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := organization.LoadByID(ctx, tx, scope, req.OrganizationID); err != nil {
				return fmt.Errorf("cannot load organization: %w", err)
			}

			if err := risk.Insert(ctx, tx, scope); err != nil {
				return err
			}

			if err := coredata.UpsertSearchResource(
				ctx,
				tx,
				risk.ID,
				risk.OrganizationID,
				risk.Name,
				risk.SearchText(),
			); err != nil {
				return fmt.Errorf("cannot sync search: %w", err)
			}

			if err := insertRiskChange(ctx, tx, scope, nil, risk, coredata.RiskChangeInput{}, req.IdentityID, now); err != nil {
				return fmt.Errorf("cannot record risk change: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot create risk: %w", err)
	}

	return risk, nil
}

func (s RiskService) Get(
	ctx context.Context, scope coredata.Scoper,
	riskID gid.GID,
) (*coredata.Risk, error) {
	risk := &coredata.Risk{}

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return risk.LoadByID(ctx, conn, scope, riskID)
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot get risk: %w", err)
	}

	return risk, nil
}

func (s RiskService) GetByIDs(
	ctx context.Context, scope coredata.Scoper,
	riskIDs ...gid.GID,
) (coredata.Risks, error) {
	var risks coredata.Risks

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := risks.LoadByIDs(
				ctx,
				conn,
				scope,
				riskIDs,
			); err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
				return fmt.Errorf("cannot load risks by ids: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return risks, nil
}

func (s RiskService) Update(
	ctx context.Context, scope coredata.Scoper,
	req UpdateRiskRequest,
) (*coredata.Risk, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	risk := &coredata.Risk{ID: req.ID}

	err := s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, conn pg.Tx) error {
			if err := risk.LoadByID(ctx, conn, scope, req.ID); err != nil {
				return fmt.Errorf("cannot load risk: %w", err)
			}

			previous := *risk

			if req.Name != nil {
				risk.Name = *req.Name
			}

			if req.Description != nil {
				risk.Description = *req.Description
			}

			if req.Category != nil {
				risk.Category = *req.Category
			}

			if req.Note != nil {
				risk.Note = *req.Note
			}

			risk.UpdatedAt = time.Now()

			if err := risk.Update(ctx, conn, scope); err != nil {
				return fmt.Errorf("cannot update risk: %w", err)
			}

			if err := coredata.UpsertSearchResource(
				ctx,
				conn,
				risk.ID,
				risk.OrganizationID,
				risk.Name,
				risk.SearchText(),
			); err != nil {
				return fmt.Errorf("cannot sync search: %w", err)
			}

			if err := insertRiskChange(
				ctx,
				conn,
				scope,
				&previous,
				risk,
				coredata.RiskChangeInput{},
				req.IdentityID,
				risk.UpdatedAt,
			); err != nil {
				return fmt.Errorf("cannot record risk change: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot update risk: %w", err)
	}

	return risk, nil
}

func (s RiskService) CountRiskAnalysisHistory(
	ctx context.Context, scope coredata.Scoper,
	riskID gid.GID,
) (int, error) {
	var count int

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) (err error) {
			events := &coredata.TreatmentPlanEvents{}

			count, err = events.CountRiskAnalysisIDsByRiskID(ctx, conn, scope, riskID)
			if err != nil {
				return fmt.Errorf("cannot count risk analysis history: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return 0, fmt.Errorf("cannot count risk analysis history: %w", err)
	}

	return count, nil
}

func (s RiskService) Delete(
	ctx context.Context, scope coredata.Scoper,
	riskID gid.GID,
	identityID *gid.GID,
) error {
	risk := &coredata.Risk{}

	return s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := clearRiskSearch(ctx, tx, scope, riskID); err != nil {
				return err
			}

			if err := risk.LoadByID(ctx, tx, scope, riskID); err != nil {
				return fmt.Errorf("cannot load risk: %w", err)
			}

			if err := risk.Delete(ctx, tx, scope, riskID); err != nil {
				return err
			}

			if err := insertRiskChange(
				ctx,
				tx,
				scope,
				risk,
				nil,
				coredata.RiskChangeInput{},
				identityID,
				time.Now(),
			); err != nil {
				return fmt.Errorf("cannot record risk change: %w", err)
			}

			return nil
		},
	)
}

func (s RiskService) GetChangeEvent(
	ctx context.Context,
	scope coredata.Scoper,
	eventID gid.GID,
) (*coredata.RiskChangeEvent, error) {
	event := &coredata.RiskChangeEvent{}

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return event.LoadByID(ctx, conn, scope, eventID)
		},
	)
	if err != nil {
		return nil, err
	}

	return event, nil
}

func (s RiskService) ListChangeEvents(
	ctx context.Context,
	scope coredata.Scoper,
	riskID gid.GID,
	cursor *page.Cursor[coredata.RiskChangeEventOrderField],
) (*page.Page[*coredata.RiskChangeEvent, coredata.RiskChangeEventOrderField], error) {
	var events coredata.RiskChangeEvents

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return events.LoadByRiskID(ctx, conn, scope, riskID, cursor)
		},
	)
	if err != nil {
		return nil, err
	}

	return page.NewPage(events, cursor), nil
}

func (s RiskService) CountChangeEvents(
	ctx context.Context,
	scope coredata.Scoper,
	riskID gid.GID,
) (int, error) {
	var count int

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			var err error

			events := coredata.RiskChangeEvents{}

			count, err = events.CountByRiskID(ctx, conn, scope, riskID)
			if err != nil {
				return fmt.Errorf("cannot count risk change events: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func clearRiskSearch(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	riskID gid.GID,
) error {
	if err := coredata.LockID(ctx, conn, scope, "risks", riskID); err != nil {
		return err
	}

	if err := coredata.DeleteSearchResource(ctx, conn, riskID); err != nil {
		return fmt.Errorf("cannot delete search resource: %w", err)
	}

	return nil
}
