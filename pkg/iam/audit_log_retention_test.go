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
	"io"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/log"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/internal/test"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/page"
	"go.probo.inc/probo/pkg/validator"
)

const testRetentionDay = 24 * time.Hour

var (
	// retentionTestNow dates the rows of the other tests. No Run reaches
	// them: the canceled Run stops before it deletes anything.
	retentionTestNow = time.Date(2001, time.June, 15, 10, 30, 0, 0, time.UTC)

	// retentionRunTestNow dates the rows of the only test that calls Run.
	// Run sweeps every organization in the shared database, and at this
	// instant its cutoffs are older than any row another test writes.
	retentionRunTestNow = time.Date(1995, time.June, 15, 10, 30, 0, 0, time.UTC)
)

func TestAuditLogRetentionPolicy_Window(t *testing.T) {
	t.Parallel()

	var (
		defaults    = AuditLogRetentionPolicy{}.normalized()
		keepAll     = AuditLogRetentionPolicy{DefaultKeepAll: true}.normalized()
		capped      = AuditLogRetentionPolicy{MaxRetention: 365 * testRetentionDay}.normalized()
		cappedKeep  = AuditLogRetentionPolicy{DefaultKeepAll: true, MaxRetention: 365 * testRetentionDay}.normalized()
		serverShort = AuditLogRetentionPolicy{DefaultRetention: time.Hour}.normalized()
	)

	tests := []struct {
		name        string
		policy      AuditLogRetentionPolicy
		mode        coredata.AuditLogRetentionMode
		days        *int
		wantWindow  time.Duration
		wantDeletes bool
	}{
		{
			name:        "server default",
			policy:      defaults,
			mode:        coredata.AuditLogRetentionModeServerDefault,
			wantWindow:  DefaultAuditLogRetention,
			wantDeletes: true,
		},
		{
			name:        "server default in seconds",
			policy:      serverShort,
			mode:        coredata.AuditLogRetentionModeServerDefault,
			wantWindow:  time.Hour,
			wantDeletes: true,
		},
		{
			name:   "server keeps all",
			policy: keepAll,
			mode:   coredata.AuditLogRetentionModeServerDefault,
		},
		{
			name:   "organization keeps all",
			policy: defaults,
			mode:   coredata.AuditLogRetentionModeKeepAll,
		},
		{
			name:        "organization period",
			policy:      keepAll,
			mode:        coredata.AuditLogRetentionModeDeleteAfter,
			days:        new(730),
			wantWindow:  730 * testRetentionDay,
			wantDeletes: true,
		},
		{
			name:        "period without days follows the server",
			policy:      defaults,
			mode:        coredata.AuditLogRetentionModeDeleteAfter,
			wantWindow:  DefaultAuditLogRetention,
			wantDeletes: true,
		},
		{
			name:        "maximum caps a longer period",
			policy:      capped,
			mode:        coredata.AuditLogRetentionModeDeleteAfter,
			days:        new(730),
			wantWindow:  365 * testRetentionDay,
			wantDeletes: true,
		},
		{
			name:        "maximum keeps a shorter period",
			policy:      capped,
			mode:        coredata.AuditLogRetentionModeDeleteAfter,
			days:        new(60),
			wantWindow:  60 * testRetentionDay,
			wantDeletes: true,
		},
		{
			name:        "maximum caps keep all",
			policy:      capped,
			mode:        coredata.AuditLogRetentionModeKeepAll,
			wantWindow:  365 * testRetentionDay,
			wantDeletes: true,
		},
		{
			name:        "maximum caps a server that keeps all",
			policy:      cappedKeep,
			mode:        coredata.AuditLogRetentionModeServerDefault,
			wantWindow:  365 * testRetentionDay,
			wantDeletes: true,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				window, deletes := tt.policy.Window(tt.mode, tt.days)

				assert.Equal(t, tt.wantDeletes, deletes)
				assert.Equal(t, tt.wantWindow, window)
			},
		)
	}
}

func TestAuditLogRetentionPolicy_Normalized(t *testing.T) {
	t.Parallel()

	policy := AuditLogRetentionPolicy{
		DefaultRetention: -time.Second,
		MaxRetention:     -time.Second,
		Interval:         0,
	}.normalized()

	assert.Equal(t, DefaultAuditLogRetention, policy.DefaultRetention)
	assert.Equal(t, time.Duration(0), policy.MaxRetention)
	assert.Equal(t, DefaultAuditLogRetentionInterval, policy.Interval)
	assert.Equal(t, new(90), policy.DefaultRetentionDays())
	assert.Nil(t, policy.MaxRetentionDays())
	assert.Equal(t, MaxAuditLogRetentionDays, policy.MaxSelectableRetentionDays())
}

func TestAuditLogRetentionPolicy_Cutoff(t *testing.T) {
	t.Parallel()

	daily := AuditLogRetentionPolicy{}.normalized()
	hourly := AuditLogRetentionPolicy{Interval: time.Hour}.normalized()
	paris := time.FixedZone("UTC+1", 3600)

	assert.Equal(
		t,
		time.Date(2001, time.March, 17, 0, 0, 0, 0, time.UTC),
		daily.Cutoff(retentionTestNow, DefaultAuditLogRetention),
		"a daily run deletes entries recorded before midnight UTC, 90 days back",
	)
	assert.Equal(
		t,
		daily.Cutoff(retentionTestNow, DefaultAuditLogRetention),
		daily.Cutoff(retentionTestNow.Add(13*time.Hour), DefaultAuditLogRetention),
		"replicas that run on the same UTC day share the cutoff",
	)
	assert.Equal(
		t,
		daily.Cutoff(retentionTestNow, DefaultAuditLogRetention),
		daily.Cutoff(retentionTestNow.In(paris), DefaultAuditLogRetention),
		"the cutoff does not depend on the local time zone",
	)
	assert.Equal(
		t,
		time.Date(2001, time.June, 15, 9, 0, 0, 0, time.UTC),
		hourly.Cutoff(retentionTestNow, time.Hour),
	)
}

func TestAuditLogRetentionChoice_Validate(t *testing.T) {
	t.Parallel()

	var (
		orgID  = gid.New(gid.NewTenantID(), coredata.OrganizationEntityType)
		open   = AuditLogRetentionPolicy{}.normalized()
		capped = AuditLogRetentionPolicy{MaxRetention: 365 * testRetentionDay}.normalized()
	)

	tests := []struct {
		name      string
		policy    AuditLogRetentionPolicy
		mode      coredata.AuditLogRetentionMode
		days      *int
		wantField string
		wantCode  validator.ErrorCode
	}{
		{name: "server default", policy: open, mode: coredata.AuditLogRetentionModeServerDefault},
		{name: "keep all", policy: open, mode: coredata.AuditLogRetentionModeKeepAll},
		{name: "shortest period", policy: open, mode: coredata.AuditLogRetentionModeDeleteAfter, days: new(MinAuditLogRetentionDays)},
		{name: "longest period", policy: open, mode: coredata.AuditLogRetentionModeDeleteAfter, days: new(MaxAuditLogRetentionDays)},
		{name: "server default under a maximum", policy: capped, mode: coredata.AuditLogRetentionModeServerDefault},
		{name: "period at the maximum", policy: capped, mode: coredata.AuditLogRetentionModeDeleteAfter, days: new(365)},
		{
			name:      "unknown mode",
			policy:    open,
			mode:      coredata.AuditLogRetentionMode("FOREVER"),
			wantField: "mode",
			wantCode:  validator.ErrorCodeInvalidEnum,
		},
		{
			name:      "period without days",
			policy:    open,
			mode:      coredata.AuditLogRetentionModeDeleteAfter,
			wantField: "retention_days",
			wantCode:  validator.ErrorCodeRequired,
		},
		{
			name:      "period too short",
			policy:    open,
			mode:      coredata.AuditLogRetentionModeDeleteAfter,
			days:      new(MinAuditLogRetentionDays - 1),
			wantField: "retention_days",
			wantCode:  validator.ErrorCodeOutOfRange,
		},
		{
			name:      "period too long",
			policy:    open,
			mode:      coredata.AuditLogRetentionModeDeleteAfter,
			days:      new(MaxAuditLogRetentionDays + 1),
			wantField: "retention_days",
			wantCode:  validator.ErrorCodeOutOfRange,
		},
		{
			name:      "period over the maximum",
			policy:    capped,
			mode:      coredata.AuditLogRetentionModeDeleteAfter,
			days:      new(366),
			wantField: "retention_days",
			wantCode:  validator.ErrorCodeOutOfRange,
		},
		{
			name:      "keep all under a maximum",
			policy:    capped,
			mode:      coredata.AuditLogRetentionModeKeepAll,
			wantField: "mode",
			wantCode:  validator.ErrorCodeOutOfRange,
		},
		{
			name:      "keep all with days",
			policy:    open,
			mode:      coredata.AuditLogRetentionModeKeepAll,
			days:      new(365),
			wantField: "retention_days",
			wantCode:  validator.ErrorCodeInvalidFormat,
		},
		{
			name:      "server default with days",
			policy:    open,
			mode:      coredata.AuditLogRetentionModeServerDefault,
			days:      new(365),
			wantField: "retention_days",
			wantCode:  validator.ErrorCodeInvalidFormat,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				updateErr := UpdateAuditLogRetentionRequest{
					OrganizationID: orgID,
					Mode:           tt.mode,
					RetentionDays:  tt.days,
				}.Validate(tt.policy)
				previewErr := PreviewAuditLogRetentionRequest{
					OrganizationID: orgID,
					Mode:           tt.mode,
					RetentionDays:  tt.days,
				}.Validate(tt.policy)

				if tt.wantField == "" {
					require.NoError(t, updateErr)
					require.NoError(t, previewErr)

					return
				}

				for _, err := range []error{updateErr, previewErr} {
					var errs validator.ValidationErrors

					require.ErrorAs(t, err, &errs)

					fieldErrs := errs.ByField(tt.wantField)
					require.NotEmpty(t, fieldErrs, "expected an error on %s, got %v", tt.wantField, errs)
					assert.Equal(t, tt.wantCode, fieldErrs.First().Code)
				}
			},
		)
	}
}

func TestAuditLogRetentionHandler_PurgesEachOrganizationByItsSetting(t *testing.T) {
	t.Parallel()

	var (
		client = test.PGClient(t)
		now    = retentionRunTestNow
		cutoff = time.Date(1995, time.March, 17, 0, 0, 0, 0, time.UTC)

		serverDefault = insertRetentionOrganization(t, client, now)
		keepAll       = insertRetentionOrganization(t, client, now)
		thirtyDays    = insertRetentionOrganization(t, client, now)
		tenYears      = insertRetentionOrganization(t, client, now)
	)

	insertRetentionSetting(t, client, keepAll, coredata.AuditLogRetentionModeKeepAll, nil)
	insertRetentionSetting(t, client, thirtyDays, coredata.AuditLogRetentionModeDeleteAfter, new(30))
	insertRetentionSetting(t, client, tenYears, coredata.AuditLogRetentionModeDeleteAfter, new(3650))

	insertRetentionAuditLog(t, client, serverDefault, cutoff.Add(-time.Second))
	insertRetentionAuditLog(t, client, serverDefault, cutoff.Add(-30*testRetentionDay))
	boundary := insertRetentionAuditLog(t, client, serverDefault, cutoff)
	recent := insertRetentionAuditLog(t, client, serverDefault, now.Add(-time.Hour))

	keptForever := insertRetentionAuditLog(t, client, keepAll, now.Add(-1000*testRetentionDay))

	insertRetentionAuditLog(t, client, thirtyDays, now.Add(-31*testRetentionDay))
	withinThirtyDays := insertRetentionAuditLog(t, client, thirtyDays, now.Add(-29*testRetentionDay))

	withinTenYears := insertRetentionAuditLog(t, client, tenYears, now.Add(-1000*testRetentionDay))

	h := newTestRetentionHandler(client, AuditLogRetentionPolicy{}, now)

	require.NoError(t, h.Run(t.Context()))

	assert.Equal(t, []gid.GID{boundary, recent}, loadRetentionAuditLogIDs(t, client, serverDefault.organizationID))
	assert.Equal(t, []gid.GID{keptForever}, loadRetentionAuditLogIDs(t, client, keepAll.organizationID))
	assert.Equal(t, []gid.GID{withinThirtyDays}, loadRetentionAuditLogIDs(t, client, thirtyDays.organizationID))
	assert.Equal(t, []gid.GID{withinTenYears}, loadRetentionAuditLogIDs(t, client, tenYears.organizationID))

	assert.Equal(
		t,
		[]AuditLogPurgeMetadata{
			{
				Mode:          coredata.AuditLogRetentionModeServerDefault,
				RetentionDays: 90,
				Cutoff:        cutoff,
				DeletedCount:  2,
			},
		},
		loadRetentionPurges(t, client, serverDefault.organizationID),
	)
	assert.Equal(
		t,
		[]AuditLogPurgeMetadata{
			{
				Mode:          coredata.AuditLogRetentionModeDeleteAfter,
				RetentionDays: 30,
				Cutoff:        time.Date(1995, time.May, 16, 0, 0, 0, 0, time.UTC),
				DeletedCount:  1,
			},
		},
		loadRetentionPurges(t, client, thirtyDays.organizationID),
	)
	assert.Empty(t, loadRetentionPurges(t, client, keepAll.organizationID))
	assert.Empty(t, loadRetentionPurges(t, client, tenYears.organizationID))

	// A second replica running later the same day finds nothing to delete
	// and records nothing.
	later := newTestRetentionHandler(client, AuditLogRetentionPolicy{}, now.Add(12*time.Hour))

	require.NoError(t, later.Run(t.Context()))

	assert.Equal(t, []gid.GID{boundary, recent}, loadRetentionAuditLogIDs(t, client, serverDefault.organizationID))
	assert.Len(t, loadRetentionPurges(t, client, serverDefault.organizationID), 1)
	assert.Len(t, loadRetentionPurges(t, client, thirtyDays.organizationID), 1)
}

func TestAuditLogRetentionHandler_PurgeEntry(t *testing.T) {
	t.Parallel()

	var (
		client = test.PGClient(t)
		now    = retentionTestNow
		org    = insertRetentionOrganization(t, client, now)
	)

	insertRetentionAuditLog(t, client, org, now.Add(-100*testRetentionDay))

	h := newTestRetentionHandler(client, AuditLogRetentionPolicy{}, now)

	deleted, err := h.purgeOrganization(
		t.Context(),
		&coredata.AuditLogRetentionTarget{OrganizationID: org.organizationID},
		now,
	)
	require.NoError(t, err)
	assert.Equal(t, int64(1), deleted)

	var entries coredata.AuditLogEntries

	require.NoError(
		t,
		client.WithConn(
			t.Context(),
			func(ctx context.Context, conn pg.Querier) error {
				return entries.LoadByOrganizationID(
					ctx,
					conn,
					coredata.NewScope(org.tenantID, gid.Nil),
					org.organizationID,
					page.NewCursor(
						10,
						nil,
						page.Head,
						page.OrderBy[coredata.AuditLogEntryOrderField]{
							Field:     coredata.AuditLogEntryOrderFieldCreatedAt,
							Direction: page.OrderDirectionDesc,
						},
					),
					coredata.NewAuditLogEntryFilter().WithAction(AuditLogPurgeAction),
				)
			},
		),
	)
	require.Len(t, entries, 1)

	entry := entries[0]
	assert.Equal(t, coredata.AuditLogActorTypeSystem, entry.ActorType)
	assert.Equal(t, org.organizationID, entry.ActorID)
	assert.Equal(t, new("Audit log retention"), entry.ActorName)
	assert.Nil(t, entry.ActorEmail)
	assert.Equal(t, "AuditLog", entry.ResourceType)
	assert.Equal(t, org.organizationID, entry.ResourceID)
	assert.Equal(t, coredata.AuditLogOutcomeAllowed, entry.Outcome)
	assert.True(t, entry.CreatedAt.Equal(now))
}

func TestAuditLogRetentionHandler_MaximumCapsEveryOrganization(t *testing.T) {
	t.Parallel()

	var (
		client = test.PGClient(t)
		now    = retentionTestNow
		policy = AuditLogRetentionPolicy{
			DefaultKeepAll: true,
			MaxRetention:   365 * testRetentionDay,
		}

		serverDefault = insertRetentionOrganization(t, client, now)
		keepAll       = insertRetentionOrganization(t, client, now)
	)

	insertRetentionSetting(t, client, keepAll, coredata.AuditLogRetentionModeKeepAll, nil)

	insertRetentionAuditLog(t, client, serverDefault, now.Add(-400*testRetentionDay))
	keptByDefault := insertRetentionAuditLog(t, client, serverDefault, now.Add(-100*testRetentionDay))

	insertRetentionAuditLog(t, client, keepAll, now.Add(-400*testRetentionDay))
	keptByKeepAll := insertRetentionAuditLog(t, client, keepAll, now.Add(-100*testRetentionDay))

	h := newTestRetentionHandler(client, policy, now)

	for _, target := range []*coredata.AuditLogRetentionTarget{
		{OrganizationID: serverDefault.organizationID},
		{OrganizationID: keepAll.organizationID, Mode: new(coredata.AuditLogRetentionModeKeepAll)},
	} {
		deleted, err := h.purgeOrganization(t.Context(), target, now)
		require.NoError(t, err)
		assert.Equal(t, int64(1), deleted)
	}

	assert.Equal(t, []gid.GID{keptByDefault}, loadRetentionAuditLogIDs(t, client, serverDefault.organizationID))
	assert.Equal(t, []gid.GID{keptByKeepAll}, loadRetentionAuditLogIDs(t, client, keepAll.organizationID))

	purges := loadRetentionPurges(t, client, keepAll.organizationID)
	require.Len(t, purges, 1)
	assert.Equal(t, coredata.AuditLogRetentionModeKeepAll, purges[0].Mode)
	assert.Equal(t, 365, purges[0].RetentionDays)
	assert.Equal(t, int64(1), purges[0].DeletedCount)
}

func TestAuditLogRetentionHandler_StopsWhenCanceled(t *testing.T) {
	t.Parallel()

	var (
		client = test.PGClient(t)
		now    = retentionTestNow
		org    = insertRetentionOrganization(t, client, now)
		kept   = insertRetentionAuditLog(t, client, org, now.Add(-DefaultAuditLogRetention).Add(-testRetentionDay))
	)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	h := newTestRetentionHandler(client, AuditLogRetentionPolicy{}, now)

	err := h.Run(ctx)
	require.ErrorIs(t, err, context.Canceled)
	assert.Equal(t, []gid.GID{kept}, loadRetentionAuditLogIDs(t, client, org.organizationID))
}

func newTestRetentionHandler(
	client *pg.Client,
	policy AuditLogRetentionPolicy,
	now time.Time,
) *auditLogRetentionHandler {
	return &auditLogRetentionHandler{
		pg:        client,
		logger:    log.NewLogger(log.WithOutput(io.Discard)),
		policy:    policy.normalized(),
		batchSize: 1,
		pageSize:  2,
		now:       func() time.Time { return now },
	}
}

type retentionOrganization struct {
	tenantID       gid.TenantID
	organizationID gid.GID
}

func insertRetentionOrganization(
	t *testing.T,
	client *pg.Client,
	now time.Time,
) retentionOrganization {
	t.Helper()

	tenantID := gid.NewTenantID()
	org := retentionOrganization{
		tenantID:       tenantID,
		organizationID: gid.New(tenantID, coredata.OrganizationEntityType),
	}

	require.NoError(
		t,
		client.WithTx(
			t.Context(),
			func(ctx context.Context, tx pg.Tx) error {
				_, err := tx.Exec(
					ctx,
					`INSERT INTO organizations (id, tenant_id, name, created_at, updated_at, scim_avatar_sync_enabled, asset_inventory_enabled)
					 VALUES ($1, $2, $3, $4, $5, false, false)`,
					org.organizationID.String(),
					org.tenantID.String(),
					"audit-log-retention-"+org.organizationID.String(),
					now,
					now,
				)

				return err
			},
		),
	)

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		_ = client.WithConn(
			ctx,
			func(ctx context.Context, conn pg.Querier) error {
				_, err := conn.Exec(
					ctx,
					"DELETE FROM organizations WHERE id = $1",
					org.organizationID.String(),
				)

				return err
			},
		)
	})

	return org
}

func insertRetentionSetting(
	t *testing.T,
	client *pg.Client,
	org retentionOrganization,
	mode coredata.AuditLogRetentionMode,
	days *int,
) {
	t.Helper()

	setting := &coredata.AuditLogRetentionSetting{
		OrganizationID: org.organizationID,
		Mode:           mode,
		RetentionDays:  days,
		CreatedAt:      retentionTestNow,
		UpdatedAt:      retentionTestNow,
	}

	require.NoError(
		t,
		client.WithTx(
			t.Context(),
			func(ctx context.Context, tx pg.Tx) error {
				return setting.Upsert(ctx, tx, coredata.NewScope(org.tenantID, gid.Nil))
			},
		),
	)
}

func insertRetentionAuditLog(
	t *testing.T,
	client *pg.Client,
	org retentionOrganization,
	createdAt time.Time,
) gid.GID {
	t.Helper()

	entry := &coredata.AuditLogEntry{
		ID:             gid.New(org.tenantID, coredata.AuditLogEntryEntityType),
		OrganizationID: org.organizationID,
		ActorID:        gid.New(org.tenantID, coredata.IdentityEntityType),
		ActorType:      coredata.AuditLogActorTypeUser,
		Action:         "iam:organization:get",
		ResourceType:   "organization",
		ResourceID:     org.organizationID,
		Outcome:        coredata.AuditLogOutcomeAllowed,
		Metadata:       []byte(`{}`),
		CreatedAt:      createdAt,
		RecordedAt:     createdAt,
	}

	require.NoError(
		t,
		client.WithTx(
			t.Context(),
			func(ctx context.Context, tx pg.Tx) error {
				return entry.Insert(ctx, tx, coredata.NewScope(org.tenantID, gid.Nil))
			},
		),
	)

	return entry.ID
}

// loadRetentionAuditLogIDs returns the organization's entries other than
// the ones the worker records.
func loadRetentionAuditLogIDs(
	t *testing.T,
	client *pg.Client,
	organizationID gid.GID,
) []gid.GID {
	t.Helper()

	var ids []gid.GID

	require.NoError(
		t,
		client.WithConn(
			t.Context(),
			func(ctx context.Context, conn pg.Querier) error {
				rows, err := conn.Query(
					ctx,
					`SELECT id
					 FROM audit_log_entries
					 WHERE organization_id = @organization_id
					   AND action <> @purge_action
					 ORDER BY created_at, id`,
					pgx.StrictNamedArgs{
						"organization_id": organizationID,
						"purge_action":    AuditLogPurgeAction,
					},
				)
				if err != nil {
					return err
				}

				defer rows.Close()

				for rows.Next() {
					var id gid.GID
					if err := rows.Scan(&id); err != nil {
						return err
					}

					ids = append(ids, id)
				}

				return rows.Err()
			},
		),
	)

	return ids
}

func loadRetentionPurges(
	t *testing.T,
	client *pg.Client,
	organizationID gid.GID,
) []AuditLogPurgeMetadata {
	t.Helper()

	var purges []AuditLogPurgeMetadata

	require.NoError(
		t,
		client.WithConn(
			t.Context(),
			func(ctx context.Context, conn pg.Querier) error {
				rows, err := conn.Query(
					ctx,
					`SELECT metadata
					 FROM audit_log_entries
					 WHERE organization_id = @organization_id
					   AND action = @purge_action
					 ORDER BY created_at, id`,
					pgx.StrictNamedArgs{
						"organization_id": organizationID,
						"purge_action":    AuditLogPurgeAction,
					},
				)
				if err != nil {
					return err
				}

				defer rows.Close()

				for rows.Next() {
					var raw []byte
					if err := rows.Scan(&raw); err != nil {
						return err
					}

					var purge AuditLogPurgeMetadata
					if err := json.Unmarshal(raw, &purge); err != nil {
						return err
					}

					purges = append(purges, purge)
				}

				return rows.Err()
			},
		),
	)

	return purges
}
