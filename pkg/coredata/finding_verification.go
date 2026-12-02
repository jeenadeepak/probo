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
	"fmt"
	"maps"
	"time"

	"github.com/jackc/pgx/v5"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/gid"
)

type (
	// FindingVerification records a check of the effectiveness of the
	// corrective action of a finding. Verifications are never replaced, so a
	// reopened finding keeps the earlier ones.
	FindingVerification struct {
		FindingID         gid.GID                   `db:"finding_id"`
		OrganizationID    gid.GID                   `db:"organization_id"`
		VerifierProfileID gid.GID                   `db:"verifier_profile_id"`
		Result            FindingVerificationResult `db:"result"`
		Notes             string                    `db:"notes"`
		VerifiedAt        time.Time                 `db:"verified_at"`
		CreatedAt         time.Time                 `db:"created_at"`
	}

	FindingVerifications []*FindingVerification
)

func (v *FindingVerification) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO finding_verifications (
	finding_id,
	tenant_id,
	organization_id,
	verifier_profile_id,
	result,
	notes,
	verified_at,
	created_at
)
VALUES (
	@finding_id,
	@tenant_id,
	@organization_id,
	@verifier_profile_id,
	@result,
	@notes,
	@verified_at,
	@created_at
)
`

	args := pgx.StrictNamedArgs{
		"finding_id":          v.FindingID,
		"tenant_id":           scope.GetTenantID(),
		"organization_id":     v.OrganizationID,
		"verifier_profile_id": v.VerifierProfileID,
		"result":              v.Result,
		"notes":               v.Notes,
		"verified_at":         v.VerifiedAt,
		"created_at":          v.CreatedAt,
	}

	if _, err := conn.Exec(ctx, q, args); err != nil {
		return fmt.Errorf("cannot insert finding verification: %w", err)
	}

	return nil
}

// LoadByFindingIDs loads the verifications of the findings, newest first.
func (vs *FindingVerifications) LoadByFindingIDs(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	findingIDs []gid.GID,
) error {
	q := `
SELECT
	finding_id,
	organization_id,
	verifier_profile_id,
	result,
	notes,
	verified_at,
	created_at
FROM finding_verifications
WHERE %s
	AND finding_id = ANY(@finding_ids)
ORDER BY finding_id, verified_at DESC
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"finding_ids": findingIDs}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query finding verifications: %w", err)
	}

	results, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[FindingVerification])
	if err != nil {
		return fmt.Errorf("cannot collect finding verifications: %w", err)
	}

	*vs = results

	return nil
}
