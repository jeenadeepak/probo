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

package mcp_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
)

func TestMCP_RiskChangeEvents(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	mc := testutil.NewMCPClient(t, owner)
	riskID := factory.CreateRisk(owner, factory.Attrs{"name": "Cloud region outage"})

	mc.CallToolInto(
		"updateRisk",
		map[string]any{"id": riskID, "name": "Cloud region outage lasts a day"},
		&struct{}{},
	)

	type riskChangeEvent struct {
		ID         string  `json:"id"`
		RiskID     string  `json:"risk_id"`
		ChangeType string  `json:"change_type"`
		Before     *string `json:"before"`
		After      *string `json:"after"`
		ActorID    *string `json:"actor_id"`
	}

	var listed struct {
		RiskChangeEvents []riskChangeEvent `json:"risk_change_events"`
	}
	mc.CallToolInto("listRiskChangeEvents", map[string]any{"risk_id": riskID}, &listed)

	require.Len(t, listed.RiskChangeEvents, 2)
	assert.Equal(t, "CREATED", listed.RiskChangeEvents[1].ChangeType)

	updated := listed.RiskChangeEvents[0]
	assert.Equal(t, "UPDATED", updated.ChangeType)
	assert.Equal(t, riskID, updated.RiskID)
	require.NotNil(t, updated.Before)
	assert.JSONEq(t, `{"name":"Cloud region outage"}`, *updated.Before)
	require.NotNil(t, updated.After)
	assert.JSONEq(t, `{"name":"Cloud region outage lasts a day"}`, *updated.After)
	require.NotNil(t, updated.ActorID)
	assert.Equal(t, owner.GetProfileID().String(), *updated.ActorID)

	var got struct {
		RiskChangeEvent riskChangeEvent `json:"risk_change_event"`
	}
	mc.CallToolInto("getRiskChangeEvent", map[string]any{"id": updated.ID}, &got)
	assert.Equal(t, updated, got.RiskChangeEvent)
}
