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
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
)

func TestMCP_TreatmentPlan_RecordAcceptance(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	admin := testutil.NewClientInOrg(t, testutil.RoleAdmin, owner)
	mc := testutil.NewMCPClient(t, owner)

	riskID := factory.CreateRisk(owner)
	analysisID := factory.CreateRiskAnalysis(owner)
	factory.LinkRiskToAnalysis(owner, riskID, analysisID)
	planID := factory.CreateTreatmentPlan(
		owner,
		riskID,
		analysisID,
		factory.Attrs{
			"treatment": "ACCEPTED",
			"ownerId":   admin.GetProfileID().String(),
		},
	)

	type acceptanceOutput struct {
		TreatmentPlan struct {
			ID         string `json:"id"`
			Acceptance *struct {
				ApproverID    string  `json:"approver_id"`
				Justification string  `json:"justification"`
				Conditions    *string `json:"conditions"`
				ExpiresAt     *string `json:"expires_at"`
			} `json:"acceptance"`
		} `json:"treatment_plan"`
	}

	expiresOn := time.Now().AddDate(0, 6, 0).UTC().Format(time.DateOnly)

	var recorded acceptanceOutput
	mc.CallToolInto("recordTreatmentPlanAcceptance", map[string]any{
		"id":            planID,
		"justification": "Compensating monitoring is in place.",
		"expires_at":    expiresOn + "T00:00:00Z",
	}, &recorded)
	require.NotNil(t, recorded.TreatmentPlan.Acceptance)
	assert.Equal(t, owner.GetProfileID().String(), recorded.TreatmentPlan.Acceptance.ApproverID)
	assert.Equal(t, "Compensating monitoring is in place.", recorded.TreatmentPlan.Acceptance.Justification)
	require.NotNil(t, recorded.TreatmentPlan.Acceptance.ExpiresAt)
	assert.Contains(t, *recorded.TreatmentPlan.Acceptance.ExpiresAt, expiresOn)

	var got acceptanceOutput
	mc.CallToolInto("getTreatmentPlan", map[string]any{"id": planID}, &got)
	require.NotNil(t, got.TreatmentPlan.Acceptance)
	assert.Equal(t, "Compensating monitoring is in place.", got.TreatmentPlan.Acceptance.Justification)

	var listed struct {
		TreatmentPlans []struct {
			ID         string `json:"id"`
			Acceptance *struct {
				ApproverID string `json:"approver_id"`
			} `json:"acceptance"`
		} `json:"treatment_plans"`
	}
	mc.CallToolInto("listTreatmentPlans", map[string]any{
		"organization_id":  owner.GetOrganizationID().String(),
		"risk_analysis_id": analysisID,
	}, &listed)
	require.Len(t, listed.TreatmentPlans, 1)
	require.NotNil(t, listed.TreatmentPlans[0].Acceptance)
	assert.Equal(t, owner.GetProfileID().String(), listed.TreatmentPlans[0].Acceptance.ApproverID)

	adminMC := testutil.NewMCPClient(t, admin)
	rejected := adminMC.CallToolExpectToolError("recordTreatmentPlanAcceptance", map[string]any{
		"id":            planID,
		"justification": "The plan owner signs off their own plan.",
	})
	assert.NotEmpty(t, rejected)
}
