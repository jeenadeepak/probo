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

type findingVerificationNode struct {
	Verifier struct {
		ID string `json:"id"`
	} `json:"verifier"`
	Result     string    `json:"result"`
	Notes      string    `json:"notes"`
	VerifiedAt time.Time `json:"verifiedAt"`
}

type findingVerificationInput struct {
	kind    string
	status  string
	ownerID string
	dueDate string
}

func createFindingForVerification(t *testing.T, c *testutil.Client, in findingVerificationInput) string {
	t.Helper()

	input := map[string]any{
		"organizationId": c.GetOrganizationID().String(),
		"kind":           in.kind,
		"title":          factory.SafeName("Access review gap"),
		"status":         in.status,
		"priority":       "MEDIUM",
	}
	if in.ownerID != "" {
		input["ownerId"] = in.ownerID
	}

	if in.dueDate != "" {
		input["dueDate"] = in.dueDate
	}

	var result struct {
		CreateFinding struct {
			FindingEdge struct {
				Node struct {
					ID string `json:"id"`
				} `json:"node"`
			} `json:"findingEdge"`
		} `json:"createFinding"`
	}

	err := c.Execute(`
		mutation($input: CreateFindingInput!) {
			createFinding(input: $input) {
				findingEdge { node { id } }
			}
		}
	`, map[string]any{"input": input}, &result)
	require.NoError(t, err)

	return result.CreateFinding.FindingEdge.Node.ID
}

func verifyFinding(c *testutil.Client, findingID, result, notes string) (string, error) {
	var out struct {
		VerifyFinding struct {
			Finding struct {
				Status string `json:"status"`
			} `json:"finding"`
		} `json:"verifyFinding"`
	}

	err := c.Execute(`
		mutation($input: VerifyFindingInput!) {
			verifyFinding(input: $input) {
				finding { status }
			}
		}
	`, map[string]any{
		"input": map[string]any{
			"findingId": findingID,
			"result":    result,
			"notes":     notes,
		},
	}, &out)

	return out.VerifyFinding.Finding.Status, err
}

func queryFindingVerifications(t *testing.T, c *testutil.Client, findingID string) (string, []findingVerificationNode) {
	t.Helper()

	var result struct {
		Node struct {
			Status        string                    `json:"status"`
			Verifications []findingVerificationNode `json:"verifications"`
		} `json:"node"`
	}

	err := c.Execute(`
		query($id: ID!) {
			node(id: $id) {
				... on Finding {
					status
					verifications {
						verifier { id }
						result
						notes
						verifiedAt
					}
				}
			}
		}
	`, map[string]any{"id": findingID}, &result)
	require.NoError(t, err)

	return result.Node.Status, result.Node.Verifications
}

func updateFindingStatus(c *testutil.Client, findingID, status string) error {
	_, err := c.Do(`
		mutation($input: UpdateFindingInput!) {
			updateFinding(input: $input) { finding { id } }
		}
	`, map[string]any{
		"input": map[string]any{
			"id":     findingID,
			"status": status,
		},
	})

	return err
}

func TestFinding_Verify(t *testing.T) {
	t.Parallel()

	t.Run("effective verification closes a nonconformity", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		findingID := createFindingForVerification(t, owner, findingVerificationInput{
			kind:    "MAJOR_NONCONFORMITY",
			status:  "MITIGATED",
			ownerID: factory.CreateUser(owner),
		})

		status, err := verifyFinding(owner, findingID, "EFFECTIVE", "Sampled 20 leavers; all accounts were removed within a day.")
		require.NoError(t, err)
		assert.Equal(t, "CLOSED", status)

		status, verifications := queryFindingVerifications(t, owner, findingID)
		assert.Equal(t, "CLOSED", status)
		require.Len(t, verifications, 1)
		assert.Equal(t, owner.GetProfileID().String(), verifications[0].Verifier.ID)
		assert.Equal(t, "EFFECTIVE", verifications[0].Result)
		assert.Equal(t, "Sampled 20 leavers; all accounts were removed within a day.", verifications[0].Notes)
		assert.WithinDuration(t, time.Now(), verifications[0].VerifiedAt, time.Minute)
	})

	t.Run("not effective moves the finding back to in progress", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		findingID := createFindingForVerification(t, owner, findingVerificationInput{
			kind:    "MINOR_NONCONFORMITY",
			status:  "MITIGATED",
			ownerID: factory.CreateUser(owner),
		})

		status, err := verifyFinding(owner, findingID, "NOT_EFFECTIVE", "Two leavers still had access.")
		require.NoError(t, err)
		assert.Equal(t, "IN_PROGRESS", status)

		status, err = verifyFinding(owner, findingID, "EFFECTIVE", "Re-sampled after the fix; no access left.")
		require.NoError(t, err)
		assert.Equal(t, "CLOSED", status)

		_, verifications := queryFindingVerifications(t, owner, findingID)
		require.Len(t, verifications, 2)
		assert.Equal(t, "EFFECTIVE", verifications[0].Result, "newest first")
		assert.Equal(t, "NOT_EFFECTIVE", verifications[1].Result)
	})

	t.Run("reopening keeps the verifications", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		findingID := createFindingForVerification(t, owner, findingVerificationInput{
			kind:    "MAJOR_NONCONFORMITY",
			status:  "IN_PROGRESS",
			ownerID: factory.CreateUser(owner),
		})

		_, err := verifyFinding(owner, findingID, "EFFECTIVE", "Control works.")
		require.NoError(t, err)

		require.NoError(t, updateFindingStatus(owner, findingID, "IN_PROGRESS"))

		status, verifications := queryFindingVerifications(t, owner, findingID)
		assert.Equal(t, "IN_PROGRESS", status)
		require.Len(t, verifications, 1)
		assert.Equal(t, "EFFECTIVE", verifications[0].Result)
	})

	t.Run("rejects the owner of the finding", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		findingID := createFindingForVerification(t, owner, findingVerificationInput{
			kind:    "MINOR_NONCONFORMITY",
			status:  "MITIGATED",
			ownerID: owner.GetProfileID().String(),
		})

		_, err := verifyFinding(owner, findingID, "EFFECTIVE", "I fixed it myself.")
		testutil.RequireErrorCode(t, err, "INVALID", "the finding owner cannot verify it")

		status, verifications := queryFindingVerifications(t, owner, findingID)
		assert.Equal(t, "MITIGATED", status)
		assert.Empty(t, verifications)
	})

	t.Run("rejects a closed finding", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		findingID := createFindingForVerification(t, owner, findingVerificationInput{
			kind:   "OBSERVATION",
			status: "CLOSED",
		})

		_, err := verifyFinding(owner, findingID, "EFFECTIVE", "Already closed.")
		testutil.RequireErrorCode(t, err, "INVALID", "a closed finding cannot be verified")
	})

	t.Run("a nonconformity cannot be closed by an update", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		findingID := createFindingForVerification(t, owner, findingVerificationInput{
			kind:   "MAJOR_NONCONFORMITY",
			status: "OPEN",
		})

		err := updateFindingStatus(owner, findingID, "CLOSED")
		testutil.RequireErrorCode(t, err, "INVALID", "closing a nonconformity needs a verification")

		status, _ := queryFindingVerifications(t, owner, findingID)
		assert.Equal(t, "OPEN", status)
	})

	t.Run("a nonconformity cannot be created as closed", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)

		_, err := owner.Do(`
			mutation($input: CreateFindingInput!) {
				createFinding(input: $input) { findingEdge { node { id } } }
			}
		`, map[string]any{
			"input": map[string]any{
				"organizationId": owner.GetOrganizationID().String(),
				"kind":           "MINOR_NONCONFORMITY",
				"title":          factory.SafeName("Closed nonconformity"),
				"status":         "CLOSED",
				"priority":       "LOW",
			},
		})
		testutil.RequireErrorCode(t, err, "INVALID", "a nonconformity cannot be created as closed")
	})

	t.Run("an observation can still be closed by an update", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		findingID := createFindingForVerification(t, owner, findingVerificationInput{
			kind:   "OBSERVATION",
			status: "OPEN",
		})

		require.NoError(t, updateFindingStatus(owner, findingID, "CLOSED"))
	})

	t.Run("viewer cannot verify", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		viewer := testutil.NewClientInOrg(t, testutil.RoleViewer, owner)
		findingID := createFindingForVerification(t, owner, findingVerificationInput{
			kind:   "MINOR_NONCONFORMITY",
			status: "MITIGATED",
		})

		_, err := verifyFinding(viewer, findingID, "EFFECTIVE", "Looks fine.")
		testutil.RequireForbiddenError(t, err, "viewer cannot verify a finding")

		_, verifications := queryFindingVerifications(t, viewer, findingID)
		assert.Empty(t, verifications, "viewer can read the empty list")
	})

	t.Run("another organization cannot verify", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		otherOwner := testutil.NewClient(t, testutil.RoleOwner)
		findingID := createFindingForVerification(t, owner, findingVerificationInput{
			kind:   "MINOR_NONCONFORMITY",
			status: "MITIGATED",
		})

		_, err := verifyFinding(otherOwner, findingID, "EFFECTIVE", "Not my organization.")
		testutil.RequireForbiddenError(t, err, "another organization cannot verify a finding")

		status, verifications := queryFindingVerifications(t, owner, findingID)
		assert.Equal(t, "MITIGATED", status)
		assert.Empty(t, verifications)
	})
}

func TestFinding_ListOverdue(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)

	yesterday := time.Now().AddDate(0, 0, -1).UTC().Format(time.DateOnly) + "T00:00:00Z"
	tomorrow := time.Now().AddDate(0, 0, 1).UTC().Format(time.DateOnly) + "T00:00:00Z"

	overdueOpen := createFindingForVerification(t, owner, findingVerificationInput{
		kind: "MINOR_NONCONFORMITY", status: "OPEN", dueDate: yesterday,
	})
	overdueInProgress := createFindingForVerification(t, owner, findingVerificationInput{
		kind: "OBSERVATION", status: "IN_PROGRESS", dueDate: yesterday,
	})
	createFindingForVerification(t, owner, findingVerificationInput{
		kind: "OBSERVATION", status: "CLOSED", dueDate: yesterday,
	})
	createFindingForVerification(t, owner, findingVerificationInput{
		kind: "MINOR_NONCONFORMITY", status: "OPEN", dueDate: tomorrow,
	})
	createFindingForVerification(t, owner, findingVerificationInput{
		kind: "MINOR_NONCONFORMITY", status: "OPEN",
	})

	var result struct {
		Node struct {
			Findings struct {
				TotalCount int `json:"totalCount"`
				Edges      []struct {
					Node struct {
						ID string `json:"id"`
					} `json:"node"`
				} `json:"edges"`
			} `json:"findings"`
		} `json:"node"`
	}

	err := owner.Execute(`
		query($id: ID!, $filter: FindingFilter) {
			node(id: $id) {
				... on Organization {
					findings(first: 50, filter: $filter) {
						totalCount
						edges { node { id } }
					}
				}
			}
		}
	`, map[string]any{
		"id":     owner.GetOrganizationID().String(),
		"filter": map[string]any{"overdue": true},
	}, &result)
	require.NoError(t, err)

	ids := make([]string, 0, len(result.Node.Findings.Edges))
	for _, edge := range result.Node.Findings.Edges {
		ids = append(ids, edge.Node.ID)
	}

	assert.ElementsMatch(t, []string{overdueOpen, overdueInProgress}, ids)
	assert.Equal(t, 2, result.Node.Findings.TotalCount)
}
