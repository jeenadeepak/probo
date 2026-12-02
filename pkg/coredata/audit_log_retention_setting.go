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

package coredata

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"time"

	"github.com/jackc/pgx/v5"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/gid"
)

type (
	// AuditLogRetentionSetting is an organization's choice for how long
	// its audit log entries are kept. An organization without a setting
	// follows the server setting.
	AuditLogRetentionSetting struct {
		OrganizationID     gid.GID               `db:"organization_id"`
		Mode               AuditLogRetentionMode `db:"mode"`
		RetentionDays      *int                  `db:"retention_days"`
		UpdatedByProfileID *gid.GID              `db:"updated_by_profile_id"`
		CreatedAt          time.Time             `db:"created_at"`
		UpdatedAt          time.Time             `db:"updated_at"`
	}

	// AuditLogRetentionTarget is an organization and its stored retention
	// choice. Mode and RetentionDays are nil when the organization never
	// changed the setting.
	AuditLogRetentionTarget struct {
		OrganizationID gid.GID                `db:"organization_id"`
		Mode           *AuditLogRetentionMode `db:"mode"`
		RetentionDays  *int                   `db:"retention_days"`
	}
)

// LoadByOrganizationID returns ErrResourceNotFound when the organization
// never changed the setting.
func (s *AuditLogRetentionSetting) LoadByOrganizationID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
) error {
	q := `
SELECT
    organization_id,
    mode,
    retention_days,
    updated_by_profile_id,
    created_at,
    updated_at
FROM
    audit_log_retention_settings
WHERE
    %s
    AND organization_id = @organization_id
LIMIT 1;
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"organization_id": organizationID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query audit_log_retention_settings: %w", err)
	}

	setting, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[AuditLogRetentionSetting])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect audit log retention setting: %w", err)
	}

	*s = setting

	return nil
}

// Upsert stores the setting. created_at keeps the first change; the other
// columns take the new values.
func (s *AuditLogRetentionSetting) Upsert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO audit_log_retention_settings (
    organization_id,
    tenant_id,
    mode,
    retention_days,
    updated_by_profile_id,
    created_at,
    updated_at
) VALUES (
    @organization_id,
    @tenant_id,
    @mode,
    @retention_days,
    @updated_by_profile_id,
    @created_at,
    @updated_at
)
ON CONFLICT (organization_id) DO UPDATE
SET
    mode = EXCLUDED.mode,
    retention_days = EXCLUDED.retention_days,
    updated_by_profile_id = EXCLUDED.updated_by_profile_id,
    updated_at = EXCLUDED.updated_at
RETURNING
    organization_id,
    mode,
    retention_days,
    updated_by_profile_id,
    created_at,
    updated_at
`

	args := pgx.StrictNamedArgs{
		"organization_id":       s.OrganizationID,
		"tenant_id":             scope.GetTenantID(),
		"mode":                  s.Mode,
		"retention_days":        s.RetentionDays,
		"updated_by_profile_id": s.UpdatedByProfileID,
		"created_at":            s.CreatedAt,
		"updated_at":            s.UpdatedAt,
	}

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot upsert audit log retention setting: %w", err)
	}

	setting, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[AuditLogRetentionSetting])
	if err != nil {
		return fmt.Errorf("cannot collect upserted audit log retention setting: %w", err)
	}

	*s = setting

	return nil
}

// LoadAuditLogRetentionTargets returns up to limit organizations whose id
// sorts after after (all of them when after is nil), in id order, with
// their stored retention choice. It reads every tenant: only the
// retention worker calls it.
func LoadAuditLogRetentionTargets(
	ctx context.Context,
	conn pg.Querier,
	after *gid.GID,
	limit int,
) ([]*AuditLogRetentionTarget, error) {
	q := `
SELECT
    o.id AS organization_id,
    s.mode,
    s.retention_days
FROM
    organizations o
LEFT JOIN
    audit_log_retention_settings s ON s.organization_id = o.id
WHERE
    @after::text IS NULL
    OR o.id > @after::text
ORDER BY
    o.id
LIMIT @limit
`

	args := pgx.StrictNamedArgs{
		"after": after,
		"limit": limit,
	}

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return nil, fmt.Errorf("cannot query audit log retention targets: %w", err)
	}

	targets, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[AuditLogRetentionTarget])
	if err != nil {
		return nil, fmt.Errorf("cannot collect audit log retention targets: %w", err)
	}

	return targets, nil
}
