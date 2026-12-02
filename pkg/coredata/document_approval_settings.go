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
	// DocumentApprovalSettings holds the rules an organization applies when
	// its documents are published and approved. An organization without a
	// row uses the defaults chosen by the service.
	DocumentApprovalSettings struct {
		OrganizationID    gid.GID   `db:"organization_id"`
		BlockSelfApproval bool      `db:"block_self_approval"`
		RequireApproval   bool      `db:"require_approval"`
		MinimumApprovers  int       `db:"minimum_approvers"`
		CreatedAt         time.Time `db:"created_at"`
		UpdatedAt         time.Time `db:"updated_at"`
	}
)

func (s *DocumentApprovalSettings) LoadByOrganizationID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
) error {
	q := `
SELECT
    organization_id,
    block_self_approval,
    require_approval,
    minimum_approvers,
    created_at,
    updated_at
FROM
    document_approval_settings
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
		return fmt.Errorf("cannot query document approval settings: %w", err)
	}

	settings, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[DocumentApprovalSettings])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect document approval settings: %w", err)
	}

	*s = settings

	return nil
}

// Upsert writes the settings of the organization, creating the row on the
// first write. The receiver is synced with the stored row, so CreatedAt
// keeps the time of the first write.
func (s *DocumentApprovalSettings) Upsert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO document_approval_settings (
    organization_id,
    tenant_id,
    block_self_approval,
    require_approval,
    minimum_approvers,
    created_at,
    updated_at
) VALUES (
    @organization_id,
    @tenant_id,
    @block_self_approval,
    @require_approval,
    @minimum_approvers,
    @created_at,
    @updated_at
)
ON CONFLICT (organization_id) DO UPDATE
SET
    block_self_approval = EXCLUDED.block_self_approval,
    require_approval = EXCLUDED.require_approval,
    minimum_approvers = EXCLUDED.minimum_approvers,
    updated_at = EXCLUDED.updated_at
WHERE
    document_approval_settings.tenant_id = EXCLUDED.tenant_id
RETURNING
    organization_id,
    block_self_approval,
    require_approval,
    minimum_approvers,
    created_at,
    updated_at
`

	args := pgx.StrictNamedArgs{
		"organization_id":     s.OrganizationID,
		"tenant_id":           scope.GetTenantID(),
		"block_self_approval": s.BlockSelfApproval,
		"require_approval":    s.RequireApproval,
		"minimum_approvers":   s.MinimumApprovers,
		"created_at":          s.CreatedAt,
		"updated_at":          s.UpdatedAt,
	}

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot upsert document approval settings: %w", err)
	}

	settings, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[DocumentApprovalSettings])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect document approval settings: %w", err)
	}

	*s = settings

	return nil
}
