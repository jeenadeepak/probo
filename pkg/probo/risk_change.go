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
	"fmt"
	"time"

	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

func insertRiskChange(
	ctx context.Context,
	conn pg.Tx,
	scope coredata.Scoper,
	before *coredata.Risk,
	after *coredata.Risk,
	input coredata.RiskChangeInput,
	identityID *gid.GID,
	observedAt time.Time,
) error {
	changeType, beforeJSON, afterJSON, write, err := coredata.DiffRiskChange(before, after, input)
	if err != nil {
		return fmt.Errorf("cannot diff risk: %w", err)
	}

	if !write {
		return nil
	}

	risk := after
	if risk == nil {
		risk = before
	}

	actorID, err := actorProfileID(ctx, conn, scope, identityID, risk.OrganizationID)
	if err != nil {
		return err
	}

	event := &coredata.RiskChangeEvent{
		ID:             gid.New(scope.GetTenantID(), coredata.RiskChangeEventEntityType),
		OrganizationID: risk.OrganizationID,
		RiskID:         risk.ID,
		ObservedAt:     observedAt,
		ActorID:        actorID,
		ChangeType:     changeType,
		Before:         beforeJSON,
		After:          afterJSON,
	}

	if err := event.Insert(ctx, conn, scope); err != nil {
		return fmt.Errorf("cannot insert risk change event: %w", err)
	}

	return nil
}

// riskLinkChange is a risk's link set before and after one link is added
// or removed.
func riskLinkChange(before []gid.GID, id gid.GID, linked bool) *coredata.RiskLinkChange {
	if linked {
		return &coredata.RiskLinkChange{Before: before, After: appendGID(before, id)}
	}

	return &coredata.RiskLinkChange{Before: before, After: removeGID(before, id)}
}
