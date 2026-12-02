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

package iam

import (
	"context"
	"encoding/json"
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
	AuditLogRetentionService struct {
		pg     *pg.Client
		policy AuditLogRetentionPolicy
		now    func() time.Time
	}

	// AuditLogRetention is how long an organization keeps its audit log
	// entries: its own choice, the window that applies once the server
	// default and maximum are taken into account, and what the next run
	// deletes. UpdatedAt is nil until someone changes the setting.
	AuditLogRetention struct {
		OrganizationID     gid.GID
		Mode               coredata.AuditLogRetentionMode
		RetentionDays      *int
		UpdatedByProfileID *gid.GID
		UpdatedAt          *time.Time
		Policy             AuditLogRetentionPolicy
		Deletes            bool
		Window             time.Duration
		Cutoff             *time.Time
		ExpiredEntryCount  int
		LastPurge          *AuditLogPurge
	}

	// AuditLogPurge is the latest run that deleted entries of an
	// organization, read from its AuditLogPurgeAction entry.
	AuditLogPurge struct {
		EntryID      gid.GID
		RanAt        time.Time
		Cutoff       time.Time
		DeletedCount int64
	}

	// AuditLogRetentionPreview is what a choice would delete at the next
	// run.
	AuditLogRetentionPreview struct {
		Deletes    bool
		Window     time.Duration
		Cutoff     *time.Time
		EntryCount int
	}

	PreviewAuditLogRetentionRequest struct {
		OrganizationID gid.GID
		Mode           coredata.AuditLogRetentionMode
		RetentionDays  *int
	}

	UpdateAuditLogRetentionRequest struct {
		OrganizationID gid.GID
		Mode           coredata.AuditLogRetentionMode
		RetentionDays  *int
		IdentityID     gid.GID
	}
)

// EffectiveRetentionDays is the window in whole days, or nil when no
// entry is deleted.
func (r AuditLogRetention) EffectiveRetentionDays() *int {
	if !r.Deletes {
		return nil
	}

	return new(retentionDays(r.Window))
}

// EffectiveRetentionDays is the window in whole days, or nil when no
// entry would be deleted.
func (p AuditLogRetentionPreview) EffectiveRetentionDays() *int {
	if !p.Deletes {
		return nil
	}

	return new(retentionDays(p.Window))
}

func NewAuditLogRetentionService(pgClient *pg.Client, policy AuditLogRetentionPolicy) *AuditLogRetentionService {
	return &AuditLogRetentionService{
		pg:     pgClient,
		policy: policy.normalized(),
		now:    time.Now,
	}
}

// Policy returns the server's part of audit log retention.
func (s *AuditLogRetentionService) Policy() AuditLogRetentionPolicy {
	return s.policy
}

func (req PreviewAuditLogRetentionRequest) Validate(policy AuditLogRetentionPolicy) error {
	v := validator.New()

	v.Check(req.OrganizationID, "organization_id", validator.Required(), validator.GID(coredata.OrganizationEntityType))
	checkAuditLogRetentionChoice(v, policy, req.Mode, req.RetentionDays)

	return v.Error()
}

func (req UpdateAuditLogRetentionRequest) Validate(policy AuditLogRetentionPolicy) error {
	v := validator.New()

	v.Check(req.OrganizationID, "organization_id", validator.Required(), validator.GID(coredata.OrganizationEntityType))
	checkAuditLogRetentionChoice(v, policy, req.Mode, req.RetentionDays)

	return v.Error()
}

// checkAuditLogRetentionChoice accepts a period only with DELETE_AFTER,
// from MinAuditLogRetentionDays to MaxSelectableRetentionDays. KEEP_ALL is
// refused when the server caps retention, since entries would be deleted
// anyway.
func checkAuditLogRetentionChoice(
	v *validator.Validator,
	policy AuditLogRetentionPolicy,
	mode coredata.AuditLogRetentionMode,
	retentionDays *int,
) {
	v.Check(mode, "mode", validator.Required(), validator.OneOfSlice(coredata.AuditLogRetentionModes()))

	switch mode {
	case coredata.AuditLogRetentionModeDeleteAfter:
		v.Check(
			retentionDays,
			"retention_days",
			validator.Required(),
			validator.Min(MinAuditLogRetentionDays),
			validator.Max(policy.MaxSelectableRetentionDays()),
		)
	case coredata.AuditLogRetentionModeKeepAll:
		v.Check(retentionDays, "retention_days", mustBeEmpty())
		v.Check(mode, "mode", keepAllAllowed(policy))
	default:
		v.Check(retentionDays, "retention_days", mustBeEmpty())
	}
}

func mustBeEmpty() validator.ValidatorFunc {
	return func(value any) *validator.ValidationError {
		if value == nil {
			return nil
		}

		return &validator.ValidationError{
			Code:    validator.ErrorCodeInvalidFormat,
			Message: "must be empty unless mode is DELETE_AFTER",
		}
	}
}

func keepAllAllowed(policy AuditLogRetentionPolicy) validator.ValidatorFunc {
	return func(_ any) *validator.ValidationError {
		capDays := policy.MaxRetentionDays()
		if capDays == nil {
			return nil
		}

		return &validator.ValidationError{
			Code:    validator.ErrorCodeOutOfRange,
			Message: fmt.Sprintf("this server deletes entries after at most %d days", *capDays),
		}
	}
}

// Get returns the organization's retention and what the next run deletes.
func (s *AuditLogRetentionService) Get(
	ctx context.Context,
	scope coredata.Scoper,
	organizationID gid.GID,
) (*AuditLogRetention, error) {
	retention := &AuditLogRetention{
		OrganizationID: organizationID,
		Mode:           coredata.AuditLogRetentionModeServerDefault,
		Policy:         s.policy,
	}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			setting := &coredata.AuditLogRetentionSetting{}

			err := setting.LoadByOrganizationID(ctx, conn, scope, organizationID)
			switch {
			case err == nil:
				retention.Mode = setting.Mode
				retention.RetentionDays = setting.RetentionDays
				retention.UpdatedByProfileID = setting.UpdatedByProfileID
				retention.UpdatedAt = &setting.UpdatedAt
			case errors.Is(err, coredata.ErrResourceNotFound):
			default:
				return fmt.Errorf("cannot load audit log retention setting: %w", err)
			}

			retention.Window, retention.Deletes = s.policy.Window(retention.Mode, retention.RetentionDays)
			if retention.Deletes {
				cutoff := s.policy.Cutoff(s.now(), retention.Window)
				retention.Cutoff = &cutoff

				count, err := countAuditLogEntriesBefore(ctx, conn, scope, organizationID, cutoff)
				if err != nil {
					return err
				}

				retention.ExpiredEntryCount = count
			}

			lastPurge, err := loadLastAuditLogPurge(ctx, conn, scope, organizationID)
			if err != nil {
				return err
			}

			retention.LastPurge = lastPurge

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return retention, nil
}

// Preview returns what the choice in req would delete at the next run.
func (s *AuditLogRetentionService) Preview(
	ctx context.Context,
	scope coredata.Scoper,
	req PreviewAuditLogRetentionRequest,
) (*AuditLogRetentionPreview, error) {
	if err := req.Validate(s.policy); err != nil {
		return nil, err
	}

	preview := &AuditLogRetentionPreview{}

	preview.Window, preview.Deletes = s.policy.Window(req.Mode, req.RetentionDays)
	if !preview.Deletes {
		return preview, nil
	}

	cutoff := s.policy.Cutoff(s.now(), preview.Window)
	preview.Cutoff = &cutoff

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			count, err := countAuditLogEntriesBefore(ctx, conn, scope, req.OrganizationID, cutoff)
			if err != nil {
				return err
			}

			preview.EntryCount = count

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return preview, nil
}

// Update stores the organization's choice. The next run applies it.
func (s *AuditLogRetentionService) Update(
	ctx context.Context,
	scope coredata.Scoper,
	req UpdateAuditLogRetentionRequest,
) (*AuditLogRetention, error) {
	if err := req.Validate(s.policy); err != nil {
		return nil, err
	}

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			organization := &coredata.Organization{}
			if err := organization.LoadByID(ctx, tx, scope, req.OrganizationID); err != nil {
				return fmt.Errorf("cannot load organization: %w", err)
			}

			var updatedBy *gid.GID

			profile := &coredata.MembershipProfile{}

			err := profile.LoadByIdentityIDAndOrganizationID(ctx, tx, scope, req.IdentityID, req.OrganizationID)
			switch {
			case err == nil:
				updatedBy = &profile.ID
			case errors.Is(err, coredata.ErrResourceNotFound):
			default:
				return fmt.Errorf("cannot load profile: %w", err)
			}

			now := s.now()
			setting := &coredata.AuditLogRetentionSetting{
				OrganizationID:     req.OrganizationID,
				Mode:               req.Mode,
				RetentionDays:      req.RetentionDays,
				UpdatedByProfileID: updatedBy,
				CreatedAt:          now,
				UpdatedAt:          now,
			}

			if err := setting.Upsert(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot store audit log retention setting: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return s.Get(ctx, scope, req.OrganizationID)
}

func countAuditLogEntriesBefore(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	organizationID gid.GID,
	cutoff time.Time,
) (int, error) {
	entries := coredata.AuditLogEntries{}

	count, err := entries.CountByOrganizationID(
		ctx,
		conn,
		scope,
		organizationID,
		coredata.NewAuditLogEntryFilter().WithCreatedAtLt(cutoff),
	)
	if err != nil {
		return 0, fmt.Errorf("cannot count expired audit log entries: %w", err)
	}

	return count, nil
}

func loadLastAuditLogPurge(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	organizationID gid.GID,
) (*AuditLogPurge, error) {
	entries := coredata.AuditLogEntries{}

	cursor := page.NewCursor(
		1,
		nil,
		page.Head,
		page.OrderBy[coredata.AuditLogEntryOrderField]{
			Field:     coredata.AuditLogEntryOrderFieldCreatedAt,
			Direction: page.OrderDirectionDesc,
		},
	)

	filter := coredata.NewAuditLogEntryFilter().
		WithAction(AuditLogPurgeAction).
		WithActorType(coredata.AuditLogActorTypeSystem)

	if err := entries.LoadByOrganizationID(ctx, conn, scope, organizationID, cursor, filter); err != nil {
		return nil, fmt.Errorf("cannot load audit log purge entries: %w", err)
	}

	if len(entries) == 0 {
		return nil, nil
	}

	entry := entries[0]

	var metadata AuditLogPurgeMetadata
	if err := json.Unmarshal(entry.Metadata, &metadata); err != nil {
		return nil, fmt.Errorf("cannot decode audit log purge metadata: %w", err)
	}

	return &AuditLogPurge{
		EntryID:      entry.ID,
		RanAt:        entry.CreatedAt,
		Cutoff:       metadata.Cutoff,
		DeletedCount: metadata.DeletedCount,
	}, nil
}
