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
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"time"

	"github.com/jackc/pgx/v5"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/iam/policy"
	"go.probo.inc/probo/pkg/page"
)

type (
	RiskChangeEvent struct {
		ID             gid.GID         `db:"id"`
		OrganizationID gid.GID         `db:"organization_id"`
		RiskID         gid.GID         `db:"risk_id"`
		ObservedAt     time.Time       `db:"observed_at"`
		ActorID        *gid.GID        `db:"actor_profile_id"`
		ChangeType     RiskChangeType  `db:"change_type"`
		Before         json.RawMessage `db:"before"`
		After          json.RawMessage `db:"after"`
	}

	RiskChangeEvents []*RiskChangeEvent

	RiskLinkChange struct {
		Before []gid.GID
		After  []gid.GID
	}

	RiskChangeInput struct {
		Documents        *RiskLinkChange
		InternalControls *RiskLinkChange
		Obligations      *RiskLinkChange
	}
)

func (e RiskChangeEvent) CursorKey(orderBy RiskChangeEventOrderField) page.CursorKey {
	switch orderBy {
	case RiskChangeEventOrderFieldObservedAt:
		return page.NewCursorKey(e.ID, e.ObservedAt)
	}

	panic(fmt.Sprintf("unsupported order by: %s", orderBy))
}

func (e *RiskChangeEvent) AuthorizationAttributes(
	ctx context.Context,
	conn pg.Querier,
	resourceIDs []gid.GID,
) (policy.AttributesByID, error) {
	q := `
SELECT
	id,
	organization_id
FROM
	risk_change_events
WHERE
	id = ANY(@resource_ids)
`

	args := pgx.StrictNamedArgs{"resource_ids": resourceIDs}

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return nil, fmt.Errorf("cannot query authorization attributes: %w", err)
	}

	defer rows.Close()

	attrsByID := make(policy.AttributesByID)

	for rows.Next() {
		var id, organizationID gid.GID

		if err := rows.Scan(&id, &organizationID); err != nil {
			return nil, fmt.Errorf("cannot scan authorization attributes: %w", err)
		}

		attrsByID[id] = policy.Attributes{
			"organization_id": organizationID.String(),
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("cannot iterate authorization attributes: %w", err)
	}

	return attrsByID, nil
}

func (e *RiskChangeEvent) LoadByID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	eventID gid.GID,
) error {
	q := `
SELECT
	id,
	organization_id,
	risk_id,
	observed_at,
	actor_profile_id,
	change_type,
	before,
	after
FROM
	risk_change_events
WHERE
	%s
	AND id = @event_id
LIMIT 1
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"event_id": eventID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query risk change events: %w", err)
	}

	event, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[RiskChangeEvent])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect risk change event: %w", err)
	}

	*e = event

	return nil
}

func (e *RiskChangeEvent) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO risk_change_events (
	id,
	tenant_id,
	organization_id,
	risk_id,
	observed_at,
	actor_profile_id,
	change_type,
	before,
	after
)
VALUES (
	@id,
	@tenant_id,
	@organization_id,
	@risk_id,
	@observed_at,
	@actor_profile_id,
	@change_type,
	@before::jsonb,
	@after::jsonb
)
`

	args := pgx.StrictNamedArgs{
		"id":               e.ID,
		"tenant_id":        scope.GetTenantID(),
		"organization_id":  e.OrganizationID,
		"risk_id":          e.RiskID,
		"observed_at":      e.ObservedAt,
		"actor_profile_id": e.ActorID,
		"change_type":      e.ChangeType,
		"before":           rawJSONString(e.Before),
		"after":            rawJSONString(e.After),
	}

	if _, err := conn.Exec(ctx, q, args); err != nil {
		return fmt.Errorf("cannot insert risk change event: %w", err)
	}

	return nil
}

func (e *RiskChangeEvents) LoadByRiskID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	riskID gid.GID,
	cursor *page.Cursor[RiskChangeEventOrderField],
) error {
	q := `
SELECT
	id,
	organization_id,
	risk_id,
	observed_at,
	actor_profile_id,
	change_type,
	before,
	after
FROM
	risk_change_events
WHERE
	%s
	AND risk_id = @risk_id
	AND %s
`

	q = fmt.Sprintf(q, scope.SQLFragment(), cursor.SQLFragment())

	args := pgx.StrictNamedArgs{"risk_id": riskID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query risk change events: %w", err)
	}

	events, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[RiskChangeEvent])
	if err != nil {
		return fmt.Errorf("cannot collect risk change events: %w", err)
	}

	*e = events

	return nil
}

func (e *RiskChangeEvents) CountByRiskID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	riskID gid.GID,
) (int, error) {
	q := `
SELECT
	COUNT(id)
FROM
	risk_change_events
WHERE
	%s
	AND risk_id = @risk_id
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"risk_id": riskID}
	maps.Copy(args, scope.SQLArguments())

	row := conn.QueryRow(ctx, q, args)

	var count int
	if err := row.Scan(&count); err != nil {
		return 0, fmt.Errorf("cannot count risk change events: %w", err)
	}

	return count, nil
}

// DiffRiskChange compares a risk before and after a write. A nil before
// is a creation and a nil after a deletion: both record the risk's fields.
// An update records only the fields and link sets that changed.
func DiffRiskChange(
	before *Risk,
	after *Risk,
	input RiskChangeInput,
) (RiskChangeType, json.RawMessage, json.RawMessage, bool, error) {
	switch {
	case before == nil && after == nil:
		return "", nil, nil, false, fmt.Errorf("cannot diff risk change without a row")
	case before == nil:
		payload, err := riskChangePayload(after)
		if err != nil {
			return "", nil, nil, false, err
		}

		return RiskChangeTypeCreated, nil, payload, true, nil
	case after == nil:
		payload, err := riskChangePayload(before)
		if err != nil {
			return "", nil, nil, false, err
		}

		return RiskChangeTypeDeleted, payload, nil, true, nil
	}

	beforeMap := map[string]any{}
	afterMap := map[string]any{}
	changed := false

	recordChange(&changed, beforeMap, afterMap, "name", before.Name != after.Name, before.Name, after.Name)
	recordChange(
		&changed,
		beforeMap,
		afterMap,
		"description",
		!sameString(before.Description, after.Description),
		stringValue(before.Description),
		stringValue(after.Description),
	)
	recordChange(&changed, beforeMap, afterMap, "category", before.Category != after.Category, before.Category, after.Category)
	recordChange(&changed, beforeMap, afterMap, "note", before.Note != after.Note, before.Note, after.Note)

	recordRiskLinkChange(&changed, beforeMap, afterMap, "document_ids", input.Documents)
	recordRiskLinkChange(&changed, beforeMap, afterMap, "internal_control_ids", input.InternalControls)
	recordRiskLinkChange(&changed, beforeMap, afterMap, "obligation_ids", input.Obligations)

	if !changed {
		return "", nil, nil, false, nil
	}

	beforeJSON, err := json.Marshal(beforeMap)
	if err != nil {
		return "", nil, nil, false, fmt.Errorf("cannot encode risk change before: %w", err)
	}

	afterJSON, err := json.Marshal(afterMap)
	if err != nil {
		return "", nil, nil, false, fmt.Errorf("cannot encode risk change after: %w", err)
	}

	return RiskChangeTypeUpdated, beforeJSON, afterJSON, true, nil
}

func riskChangePayload(risk *Risk) (json.RawMessage, error) {
	payload := map[string]any{
		"name":     risk.Name,
		"category": risk.Category,
	}

	if risk.Description != nil {
		payload["description"] = *risk.Description
	}

	if risk.Note != "" {
		payload["note"] = risk.Note
	}

	encoded, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("cannot encode risk change: %w", err)
	}

	return encoded, nil
}

func recordRiskLinkChange(
	changed *bool,
	beforeMap map[string]any,
	afterMap map[string]any,
	key string,
	link *RiskLinkChange,
) {
	if link == nil {
		return
	}

	recordChange(
		changed,
		beforeMap,
		afterMap,
		key,
		!sameIDSet(link.Before, link.After),
		idList(link.Before),
		idList(link.After),
	)
}
