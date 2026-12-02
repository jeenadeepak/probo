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
	"fmt"
	"time"

	"go.gearno.de/kit/log"
	"go.gearno.de/kit/pg"
	"go.gearno.de/kit/worker"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

const (
	// DefaultAuditLogRetention is how long an audit log entry is kept
	// when neither the server nor the organization chose otherwise.
	DefaultAuditLogRetention = 90 * 24 * time.Hour

	// DefaultAuditLogRetentionInterval is how often the sweep runs.
	DefaultAuditLogRetentionInterval = 24 * time.Hour

	// MinAuditLogRetentionDays and MaxAuditLogRetentionDays bound the
	// period an organization can choose. KEEP_ALL covers longer periods.
	MinAuditLogRetentionDays = 30
	MaxAuditLogRetentionDays = 3650

	// AuditLogPurgeAction is the action of the entry a run writes in each
	// organization it deleted entries from. It is never authorized: only
	// the retention worker records it.
	AuditLogPurgeAction = "iam:audit-log:purge"

	auditLogPurgeActorName = "Audit log retention"

	auditLogRetentionDay       = 24 * time.Hour
	auditLogRetentionBatchSize = 1000
	auditLogRetentionPageSize  = 500
)

type (
	// AuditLogRetentionPolicy is the server's part of audit log retention.
	AuditLogRetentionPolicy struct {
		// DefaultRetention is how long organizations that follow the
		// server setting keep their entries. A non-positive value uses
		// DefaultAuditLogRetention.
		DefaultRetention time.Duration

		// DefaultKeepAll keeps every entry of organizations that follow
		// the server setting. MaxRetention still applies.
		DefaultKeepAll bool

		// MaxRetention caps how long any organization keeps its entries,
		// whatever it chose. Zero or less sets no cap.
		MaxRetention time.Duration

		// Interval is how often the worker runs. A non-positive value
		// uses DefaultAuditLogRetentionInterval.
		Interval time.Duration
	}

	// AuditLogPurgeMetadata is the metadata of an AuditLogPurgeAction
	// entry.
	AuditLogPurgeMetadata struct {
		Mode          coredata.AuditLogRetentionMode `json:"mode"`
		RetentionDays int                            `json:"retentionDays"`
		Cutoff        time.Time                      `json:"cutoff"`
		DeletedCount  int64                          `json:"deletedCount"`
	}

	auditLogRetentionHandler struct {
		pg        *pg.Client
		logger    *log.Logger
		policy    AuditLogRetentionPolicy
		batchSize int
		pageSize  int
		now       func() time.Time
	}
)

func (p AuditLogRetentionPolicy) normalized() AuditLogRetentionPolicy {
	if p.DefaultRetention <= 0 {
		p.DefaultRetention = DefaultAuditLogRetention
	}

	if p.MaxRetention < 0 {
		p.MaxRetention = 0
	}

	if p.Interval <= 0 {
		p.Interval = DefaultAuditLogRetentionInterval
	}

	return p
}

// Window returns how long an organization with the given choice keeps
// its entries, and false when none of them are deleted. A DELETE_AFTER
// choice without a period follows the server setting.
func (p AuditLogRetentionPolicy) Window(
	mode coredata.AuditLogRetentionMode,
	retentionDays *int,
) (time.Duration, bool) {
	var (
		window  time.Duration
		deletes bool
	)

	switch {
	case mode == coredata.AuditLogRetentionModeKeepAll:
	case mode == coredata.AuditLogRetentionModeDeleteAfter && retentionDays != nil && *retentionDays > 0:
		window, deletes = time.Duration(*retentionDays)*auditLogRetentionDay, true
	case !p.DefaultKeepAll:
		window, deletes = p.DefaultRetention, true
	}

	if p.MaxRetention > 0 && (!deletes || window > p.MaxRetention) {
		return p.MaxRetention, true
	}

	return window, deletes
}

// Cutoff returns the instant before which a run at now deletes the
// entries of an organization that keeps them for window. It is aligned
// to the run interval: replicas that run within the same interval use
// the same cutoff, so the first one deletes the expired entries and the
// others find none.
func (p AuditLogRetentionPolicy) Cutoff(now time.Time, window time.Duration) time.Time {
	return now.Truncate(p.Interval).Add(-window).UTC()
}

// DefaultRetentionDays is the server default in whole days, or nil when
// organizations that follow it keep every entry.
func (p AuditLogRetentionPolicy) DefaultRetentionDays() *int {
	if p.DefaultKeepAll {
		return nil
	}

	return new(retentionDays(p.DefaultRetention))
}

// MaxRetentionDays is the cap in whole days, or nil when there is none.
func (p AuditLogRetentionPolicy) MaxRetentionDays() *int {
	if p.MaxRetention <= 0 {
		return nil
	}

	return new(retentionDays(p.MaxRetention))
}

// MaxSelectableRetentionDays is the longest period DELETE_AFTER accepts:
// MaxAuditLogRetentionDays, or the server maximum when it is lower.
func (p AuditLogRetentionPolicy) MaxSelectableRetentionDays() int {
	maxDays := MaxAuditLogRetentionDays
	if capDays := p.MaxRetentionDays(); capDays != nil {
		maxDays = min(maxDays, *capDays)
	}

	return maxDays
}

func retentionDays(d time.Duration) int {
	return int(d / auditLogRetentionDay)
}

// NewAuditLogRetentionWorker deletes, in each organization, the audit
// log entries older than the organization's window: its own choice, or
// the server default, capped by the server maximum. It runs every
// policy.Interval; worker.WithInterval overrides that.
func NewAuditLogRetentionWorker(
	pgClient *pg.Client,
	logger *log.Logger,
	policy AuditLogRetentionPolicy,
	opts ...worker.Option,
) *worker.PeriodicWorker {
	policy = policy.normalized()

	workerOpts := append(
		[]worker.Option{worker.WithInterval(policy.Interval)},
		opts...,
	)

	return worker.NewPeriodic(
		"audit-log-retention-worker",
		&auditLogRetentionHandler{
			pg:        pgClient,
			logger:    logger,
			policy:    policy,
			batchSize: auditLogRetentionBatchSize,
			pageSize:  auditLogRetentionPageSize,
			now:       time.Now,
		},
		logger,
		workerOpts...,
	)
}

// Run walks every organization once. An organization that fails is
// logged and retried at the next run; the others still run.
func (h *auditLogRetentionHandler) Run(ctx context.Context) error {
	var (
		now    = h.now()
		after  *gid.GID
		total  int64
		failed int
	)

	for {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("cannot delete expired audit logs: %w", err)
		}

		var targets []*coredata.AuditLogRetentionTarget

		err := h.pg.WithConn(
			ctx,
			func(ctx context.Context, conn pg.Querier) error {
				var err error

				targets, err = coredata.LoadAuditLogRetentionTargets(ctx, conn, after, h.pageSize)

				return err
			},
		)
		if err != nil {
			return fmt.Errorf("cannot load audit log retention targets: %w", err)
		}

		for _, target := range targets {
			deleted, err := h.purgeOrganization(ctx, target, now)
			if err != nil {
				if ctxErr := ctx.Err(); ctxErr != nil {
					return fmt.Errorf("cannot delete expired audit logs: %w", ctxErr)
				}

				failed++

				h.logger.ErrorCtx(
					ctx,
					"cannot delete expired audit logs of organization",
					log.String("organization_id", target.OrganizationID.String()),
					log.Error(err),
				)

				continue
			}

			total += deleted
		}

		if len(targets) < h.pageSize {
			break
		}

		after = &targets[len(targets)-1].OrganizationID
	}

	if total > 0 {
		h.logger.InfoCtx(
			ctx,
			"deleted expired audit logs",
			log.Int64("count", total),
		)
	}

	if failed > 0 {
		return fmt.Errorf("cannot delete expired audit logs of %d organizations", failed)
	}

	return nil
}

// purgeOrganization deletes the organization's expired entries and, when
// there were some, records one AuditLogPurgeAction entry in the same
// transaction, so every deleted entry is accounted for.
func (h *auditLogRetentionHandler) purgeOrganization(
	ctx context.Context,
	target *coredata.AuditLogRetentionTarget,
	now time.Time,
) (int64, error) {
	mode := coredata.AuditLogRetentionModeServerDefault
	if target.Mode != nil {
		mode = *target.Mode
	}

	window, deletes := h.policy.Window(mode, target.RetentionDays)
	if !deletes {
		return 0, nil
	}

	var (
		cutoff  = h.policy.Cutoff(now, window)
		scope   = coredata.NewScopeFromObjectID(target.OrganizationID)
		deleted int64
	)

	err := h.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			for {
				if err := ctx.Err(); err != nil {
					return err
				}

				count, err := coredata.DeleteOrganizationAuditLogEntriesBeforeBatch(
					ctx,
					tx,
					scope,
					target.OrganizationID,
					cutoff,
					h.batchSize,
				)
				if err != nil {
					return fmt.Errorf("cannot delete expired audit log batch: %w", err)
				}

				deleted += count

				// A short batch can mean another replica holds part of
				// these rows. Stop only when a batch finds nothing left.
				if count == 0 {
					break
				}
			}

			if deleted == 0 {
				return nil
			}

			entry, err := newAuditLogPurgeEntry(
				target.OrganizationID,
				AuditLogPurgeMetadata{
					Mode:          mode,
					RetentionDays: retentionDays(window),
					Cutoff:        cutoff,
					DeletedCount:  deleted,
				},
				h.now(),
			)
			if err != nil {
				return err
			}

			if err := entry.Insert(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot insert audit log purge entry: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return 0, err
	}

	return deleted, nil
}

func newAuditLogPurgeEntry(
	organizationID gid.GID,
	metadata AuditLogPurgeMetadata,
	now time.Time,
) (*coredata.AuditLogEntry, error) {
	rawMetadata, err := json.Marshal(metadata)
	if err != nil {
		return nil, fmt.Errorf("cannot encode audit log purge metadata: %w", err)
	}

	return &coredata.AuditLogEntry{
		ID:             gid.New(organizationID.TenantID(), coredata.AuditLogEntryEntityType),
		OrganizationID: organizationID,
		ActorID:        organizationID,
		ActorType:      coredata.AuditLogActorTypeSystem,
		ActorName:      new(auditLogPurgeActorName),
		Action:         AuditLogPurgeAction,
		ResourceType:   resourceTypeFromAction(AuditLogPurgeAction),
		ResourceID:     organizationID,
		Outcome:        coredata.AuditLogOutcomeAllowed,
		Metadata:       rawMetadata,
		CreatedAt:      now,
		RecordedAt:     now,
	}, nil
}
