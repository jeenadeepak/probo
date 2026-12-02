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

package console_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
)

const recordTreatmentPlanAcceptanceMutation = `
	mutation($input: RecordTreatmentPlanAcceptanceInput!) {
		recordTreatmentPlanAcceptance(input: $input) {
			treatmentPlan {
				id
				acceptance {
					approver { id }
					justification
					conditions
					acceptedAt
					expiresAt
				}
			}
		}
	}
`

type treatmentPlanAcceptance struct {
	Approver struct {
		ID string `json:"id"`
	} `json:"approver"`
	Justification string     `json:"justification"`
	Conditions    *string    `json:"conditions"`
	AcceptedAt    time.Time  `json:"acceptedAt"`
	ExpiresAt     *time.Time `json:"expiresAt"`
}

func recordTreatmentPlanAcceptance(c *testutil.Client, input map[string]any) (*treatmentPlanAcceptance, error) {
	var result struct {
		RecordTreatmentPlanAcceptance struct {
			TreatmentPlan struct {
				Acceptance *treatmentPlanAcceptance `json:"acceptance"`
			} `json:"treatmentPlan"`
		} `json:"recordTreatmentPlanAcceptance"`
	}

	err := c.Execute(recordTreatmentPlanAcceptanceMutation, map[string]any{"input": input}, &result)

	return result.RecordTreatmentPlanAcceptance.TreatmentPlan.Acceptance, err
}

func queryTreatmentPlanAcceptance(t *testing.T, c *testutil.Client, treatmentPlanID string) *treatmentPlanAcceptance {
	t.Helper()

	var result struct {
		Node struct {
			Acceptance *treatmentPlanAcceptance `json:"acceptance"`
		} `json:"node"`
	}

	err := c.Execute(`
		query($id: ID!) {
			node(id: $id) {
				... on TreatmentPlan {
					acceptance {
						approver { id }
						justification
						conditions
						acceptedAt
						expiresAt
					}
				}
			}
		}
	`, map[string]any{"id": treatmentPlanID}, &result)
	require.NoError(t, err)

	return result.Node.Acceptance
}

// reviewDay returns the UTC calendar day the given number of months from now.
func reviewDay(months int) string {
	return time.Now().AddDate(0, months, 0).UTC().Format(time.DateOnly)
}

func createAcceptedTreatmentPlan(owner *testutil.Client, planOwnerID string) (string, string) {
	riskID := factory.CreateRisk(owner)
	analysisID := factory.CreateRiskAnalysis(owner)
	factory.LinkRiskToAnalysis(owner, riskID, analysisID)
	planID := factory.CreateTreatmentPlan(
		owner,
		riskID,
		analysisID,
		factory.Attrs{
			"treatment": "ACCEPTED",
			"ownerId":   planOwnerID,
		},
	)

	return analysisID, planID
}

func TestTreatmentPlan_RecordAcceptance(t *testing.T) {
	t.Parallel()

	t.Run("records the caller as approver", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		admin := testutil.NewClientInOrg(t, testutil.RoleAdmin, owner)
		_, planID := createAcceptedTreatmentPlan(owner, admin.GetProfileID().String())
		expiresOn := reviewDay(6)

		acceptance, err := recordTreatmentPlanAcceptance(owner, map[string]any{
			"treatmentPlanId": planID,
			"justification":   "Compensating monitoring is in place.",
			"conditions":      "Review after the next penetration test.",
			"expiresAt":       expiresOn + "T00:00:00Z",
		})
		require.NoError(t, err)
		require.NotNil(t, acceptance)
		assert.Equal(t, owner.GetProfileID().String(), acceptance.Approver.ID)
		assert.Equal(t, "Compensating monitoring is in place.", acceptance.Justification)
		require.NotNil(t, acceptance.Conditions)
		assert.Equal(t, "Review after the next penetration test.", *acceptance.Conditions)
		require.NotNil(t, acceptance.ExpiresAt)
		assert.Equal(t, expiresOn, acceptance.ExpiresAt.UTC().Format(time.DateOnly))
		assert.WithinDuration(t, time.Now(), acceptance.AcceptedAt, time.Minute)

		persisted := queryTreatmentPlanAcceptance(t, owner, planID)
		require.NotNil(t, persisted)
		assert.Equal(t, owner.GetProfileID().String(), persisted.Approver.ID)
	})

	t.Run("replaces the previous decision", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		admin := testutil.NewClientInOrg(t, testutil.RoleAdmin, owner)
		_, planID := createAcceptedTreatmentPlan(owner, owner.GetProfileID().String())

		_, err := recordTreatmentPlanAcceptance(admin, map[string]any{
			"treatmentPlanId": planID,
			"justification":   "First decision.",
			"expiresAt":       reviewDay(2) + "T00:00:00Z",
		})
		require.NoError(t, err)

		acceptance, err := recordTreatmentPlanAcceptance(admin, map[string]any{
			"treatmentPlanId": planID,
			"justification":   "Second decision.",
		})
		require.NoError(t, err)
		require.NotNil(t, acceptance)
		assert.Equal(t, "Second decision.", acceptance.Justification)
		assert.Nil(t, acceptance.ExpiresAt)
		assert.Equal(t, admin.GetProfileID().String(), acceptance.Approver.ID)
	})

	t.Run("rejects the owner of the plan", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		_, planID := createAcceptedTreatmentPlan(owner, owner.GetProfileID().String())

		_, err := recordTreatmentPlanAcceptance(owner, map[string]any{
			"treatmentPlanId": planID,
			"justification":   "I accept my own risk.",
		})
		testutil.RequireErrorCode(t, err, "INVALID", "the plan owner cannot sign off their own plan")
		assert.Nil(t, queryTreatmentPlanAcceptance(t, owner, planID))
	})

	t.Run("rejects a review date in the past", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		admin := testutil.NewClientInOrg(t, testutil.RoleAdmin, owner)
		_, planID := createAcceptedTreatmentPlan(owner, admin.GetProfileID().String())

		_, err := recordTreatmentPlanAcceptance(owner, map[string]any{
			"treatmentPlanId": planID,
			"justification":   "Accepted until yesterday.",
			"expiresAt":       time.Now().AddDate(0, 0, -1).UTC().Format(time.RFC3339),
		})
		testutil.RequireErrorCode(t, err, "INVALID", "a review date in the past must be rejected")
		assert.Nil(t, queryTreatmentPlanAcceptance(t, owner, planID))
	})

	t.Run("rejects a plan that is not accepted", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		admin := testutil.NewClientInOrg(t, testutil.RoleAdmin, owner)
		riskID := factory.CreateRisk(owner)
		analysisID := factory.CreateRiskAnalysis(owner)
		factory.LinkRiskToAnalysis(owner, riskID, analysisID)
		planID := factory.CreateTreatmentPlan(
			owner,
			riskID,
			analysisID,
			factory.Attrs{"ownerId": admin.GetProfileID().String()},
		)

		_, err := recordTreatmentPlanAcceptance(owner, map[string]any{
			"treatmentPlanId": planID,
			"justification":   "Not an accepted plan.",
		})
		testutil.RequireErrorCode(t, err, "INVALID", "only accepted plans can be signed off")
	})

	t.Run("is cleared when the treatment changes", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		admin := testutil.NewClientInOrg(t, testutil.RoleAdmin, owner)
		_, planID := createAcceptedTreatmentPlan(owner, admin.GetProfileID().String())

		_, err := recordTreatmentPlanAcceptance(owner, map[string]any{
			"treatmentPlanId": planID,
			"justification":   "Accepted for now.",
		})
		require.NoError(t, err)

		_, err = owner.Do(`
			mutation($input: UpdateTreatmentPlanInput!) {
				updateTreatmentPlan(input: $input) { treatmentPlan { id } }
			}
		`, map[string]any{
			"input": map[string]any{
				"id":        planID,
				"treatment": "MITIGATED",
			},
		})
		require.NoError(t, err)
		assert.Nil(t, queryTreatmentPlanAcceptance(t, owner, planID))
	})

	t.Run("is kept by fork", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		admin := testutil.NewClientInOrg(t, testutil.RoleAdmin, owner)
		analysisID, planID := createAcceptedTreatmentPlan(owner, admin.GetProfileID().String())
		expiresOn := reviewDay(1)

		_, err := recordTreatmentPlanAcceptance(owner, map[string]any{
			"treatmentPlanId": planID,
			"justification":   "Accepted for a month.",
			"expiresAt":       expiresOn + "T00:00:00Z",
		})
		require.NoError(t, err)

		var forked forkRiskAnalysisResult

		err = owner.Execute(forkRiskAnalysisMutation, map[string]any{
			"input": map[string]any{
				"riskAnalysisId": analysisID,
				"name":           factory.SafeName("Forked Analysis"),
			},
		}, &forked)
		require.NoError(t, err)

		var plans struct {
			Node struct {
				TreatmentPlans struct {
					Edges []struct {
						Node struct {
							Acceptance *treatmentPlanAcceptance `json:"acceptance"`
						} `json:"node"`
					} `json:"edges"`
				} `json:"treatmentPlans"`
			} `json:"node"`
		}

		err = owner.Execute(`
			query($id: ID!) {
				node(id: $id) {
					... on RiskAnalysis {
						treatmentPlans(first: 10) {
							edges {
								node {
									acceptance {
										approver { id }
										justification
										conditions
										acceptedAt
										expiresAt
									}
								}
							}
						}
					}
				}
			}
		`, map[string]any{"id": forked.ForkRiskAnalysis.RiskAnalysisEdge.Node.ID}, &plans)
		require.NoError(t, err)
		require.Len(t, plans.Node.TreatmentPlans.Edges, 1)

		acceptance := plans.Node.TreatmentPlans.Edges[0].Node.Acceptance
		require.NotNil(t, acceptance)
		assert.Equal(t, "Accepted for a month.", acceptance.Justification)
		require.NotNil(t, acceptance.ExpiresAt)
		assert.Equal(t, expiresOn, acceptance.ExpiresAt.UTC().Format(time.DateOnly))
	})

	t.Run("viewer can read but cannot record", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		admin := testutil.NewClientInOrg(t, testutil.RoleAdmin, owner)
		viewer := testutil.NewClientInOrg(t, testutil.RoleViewer, owner)
		_, planID := createAcceptedTreatmentPlan(owner, admin.GetProfileID().String())

		_, err := recordTreatmentPlanAcceptance(viewer, map[string]any{
			"treatmentPlanId": planID,
			"justification":   "Viewer decision.",
		})
		testutil.RequireForbiddenError(t, err, "viewer cannot record an acceptance")

		_, err = recordTreatmentPlanAcceptance(owner, map[string]any{
			"treatmentPlanId": planID,
			"justification":   "Owner decision.",
		})
		require.NoError(t, err)

		acceptance := queryTreatmentPlanAcceptance(t, viewer, planID)
		require.NotNil(t, acceptance)
		assert.Equal(t, "Owner decision.", acceptance.Justification)
	})

	t.Run("another organization cannot record", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		admin := testutil.NewClientInOrg(t, testutil.RoleAdmin, owner)
		otherOwner := testutil.NewClient(t, testutil.RoleOwner)
		_, planID := createAcceptedTreatmentPlan(owner, admin.GetProfileID().String())

		_, err := recordTreatmentPlanAcceptance(otherOwner, map[string]any{
			"treatmentPlanId": planID,
			"justification":   "Not my organization.",
		})
		testutil.RequireForbiddenError(t, err, "another organization cannot record an acceptance")
		assert.Nil(t, queryTreatmentPlanAcceptance(t, owner, planID))
	})
}
