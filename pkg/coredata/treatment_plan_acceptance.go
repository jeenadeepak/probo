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
	TreatmentPlanAcceptance struct {
		TreatmentPlanID   gid.GID    `db:"treatment_plan_id"`
		OrganizationID    gid.GID    `db:"organization_id"`
		ApproverProfileID gid.GID    `db:"approver_profile_id"`
		Justification     string     `db:"justification"`
		Conditions        *string    `db:"conditions"`
		ExpiresAt         *time.Time `db:"expires_at"`
		AcceptedAt        time.Time  `db:"accepted_at"`
		CreatedAt         time.Time  `db:"created_at"`
		UpdatedAt         time.Time  `db:"updated_at"`
	}

	TreatmentPlanAcceptances []*TreatmentPlanAcceptance
)

// Upsert records the decision and replaces the previous decision of the
// treatment plan.
func (a *TreatmentPlanAcceptance) Upsert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO treatment_plan_acceptances (
	treatment_plan_id,
	tenant_id,
	organization_id,
	approver_profile_id,
	justification,
	conditions,
	expires_at,
	accepted_at,
	created_at,
	updated_at
)
VALUES (
	@treatment_plan_id,
	@tenant_id,
	@organization_id,
	@approver_profile_id,
	@justification,
	@conditions,
	@expires_at,
	@accepted_at,
	@created_at,
	@updated_at
)
ON CONFLICT (treatment_plan_id) DO UPDATE SET
	approver_profile_id = EXCLUDED.approver_profile_id,
	justification = EXCLUDED.justification,
	conditions = EXCLUDED.conditions,
	expires_at = EXCLUDED.expires_at,
	accepted_at = EXCLUDED.accepted_at,
	updated_at = EXCLUDED.updated_at
RETURNING
	treatment_plan_id,
	organization_id,
	approver_profile_id,
	justification,
	conditions,
	expires_at,
	accepted_at,
	created_at,
	updated_at
`

	args := pgx.StrictNamedArgs{
		"treatment_plan_id":   a.TreatmentPlanID,
		"tenant_id":           scope.GetTenantID(),
		"organization_id":     a.OrganizationID,
		"approver_profile_id": a.ApproverProfileID,
		"justification":       a.Justification,
		"conditions":          a.Conditions,
		"expires_at":          a.ExpiresAt,
		"accepted_at":         a.AcceptedAt,
		"created_at":          a.CreatedAt,
		"updated_at":          a.UpdatedAt,
	}

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot upsert treatment plan acceptance: %w", err)
	}

	result, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[TreatmentPlanAcceptance])
	if err != nil {
		return fmt.Errorf("cannot collect treatment plan acceptance: %w", err)
	}

	*a = result

	return nil
}

func (a *TreatmentPlanAcceptance) LoadByTreatmentPlanID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	treatmentPlanID gid.GID,
) error {
	q := `
SELECT
	treatment_plan_id,
	organization_id,
	approver_profile_id,
	justification,
	conditions,
	expires_at,
	accepted_at,
	created_at,
	updated_at
FROM treatment_plan_acceptances
WHERE %s
	AND treatment_plan_id = @treatment_plan_id
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"treatment_plan_id": treatmentPlanID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query treatment plan acceptance: %w", err)
	}

	result, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[TreatmentPlanAcceptance])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect treatment plan acceptance: %w", err)
	}

	*a = result

	return nil
}

func (a *TreatmentPlanAcceptances) LoadByTreatmentPlanIDs(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	treatmentPlanIDs []gid.GID,
) error {
	q := `
SELECT
	treatment_plan_id,
	organization_id,
	approver_profile_id,
	justification,
	conditions,
	expires_at,
	accepted_at,
	created_at,
	updated_at
FROM treatment_plan_acceptances
WHERE %s
	AND treatment_plan_id = ANY(@treatment_plan_ids)
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"treatment_plan_ids": treatmentPlanIDs}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query treatment plan acceptances: %w", err)
	}

	results, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[TreatmentPlanAcceptance])
	if err != nil {
		return fmt.Errorf("cannot collect treatment plan acceptances: %w", err)
	}

	*a = results

	return nil
}

func (a TreatmentPlanAcceptance) DeleteByTreatmentPlanID(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	treatmentPlanID gid.GID,
) error {
	q := `
DELETE FROM treatment_plan_acceptances
WHERE %s
	AND treatment_plan_id = @treatment_plan_id
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"treatment_plan_id": treatmentPlanID}
	maps.Copy(args, scope.SQLArguments())

	if _, err := conn.Exec(ctx, q, args); err != nil {
		return fmt.Errorf("cannot delete treatment plan acceptance: %w", err)
	}

	return nil
}
