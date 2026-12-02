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

const upcomingItemsQuery = `
	query($id: ID!, $filter: UpcomingItemFilter) {
		node(id: $id) {
			... on Organization {
				upcomingItems(filter: $filter) {
					capped
					items {
						type
						date
						title
						status
						record {
							__typename
							id
						}
					}
				}
			}
		}
	}
`

type (
	upcomingItemRecord struct {
		Typename string `json:"__typename"`
		ID       string `json:"id"`
	}

	upcomingItem struct {
		Type   string             `json:"type"`
		Date   time.Time          `json:"date"`
		Title  string             `json:"title"`
		Status *string            `json:"status"`
		Record upcomingItemRecord `json:"record"`
	}

	upcomingItemList struct {
		Capped bool           `json:"capped"`
		Items  []upcomingItem `json:"items"`
	}
)

// upcomingDay is midnight UTC, offset days from today.
func upcomingDay(offset int) time.Time {
	now := time.Now().UTC()

	return time.Date(now.Year(), now.Month(), now.Day()+offset, 0, 0, 0, 0, time.UTC)
}

func upcomingItemsVariables(client *testutil.Client, filter map[string]any) map[string]any {
	variables := map[string]any{"id": client.GetOrganizationID().String()}
	if filter != nil {
		variables["filter"] = filter
	}

	return variables
}

func listUpcomingItems(t *testing.T, client *testutil.Client, filter map[string]any) upcomingItemList {
	t.Helper()

	var result struct {
		Node struct {
			UpcomingItems upcomingItemList `json:"upcomingItems"`
		} `json:"node"`
	}

	err := client.Execute(upcomingItemsQuery, upcomingItemsVariables(client, filter), &result)
	require.NoError(t, err)

	return result.Node.UpcomingItems
}

func findUpcomingItem(items []upcomingItem, itemType string, recordID string) *upcomingItem {
	for i := range items {
		if items[i].Type == itemType && items[i].Record.ID == recordID {
			return &items[i]
		}
	}

	return nil
}

func upcomingRecordIDs(items []upcomingItem) []string {
	ids := make([]string, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.Record.ID)
	}

	return ids
}

func createUpcomingTask(
	t *testing.T,
	client *testutil.Client,
	assigneeID string,
	deadline time.Time,
	state string,
) string {
	t.Helper()

	var result struct {
		CreateTask struct {
			TaskEdge struct {
				Node struct {
					ID string `json:"id"`
				} `json:"node"`
			} `json:"taskEdge"`
		} `json:"createTask"`
	}

	err := client.Execute(
		`
		mutation($input: CreateTaskInput!) {
			createTask(input: $input) {
				taskEdge { node { id } }
			}
		}
		`,
		map[string]any{
			"input": map[string]any{
				"organizationId": client.GetOrganizationID().String(),
				"name":           factory.SafeName("Task"),
				"priority":       "MEDIUM",
				"state":          state,
				"assignedToId":   assigneeID,
				"deadline":       deadline.Format(time.RFC3339),
			},
		},
		&result,
	)
	require.NoError(t, err)

	return result.CreateTask.TaskEdge.Node.ID
}

func createUpcomingInternalControl(t *testing.T, client *testutil.Client, ownerID string, reviewerID string) string {
	t.Helper()

	var result struct {
		CreateInternalControl struct {
			InternalControlEdge struct {
				Node struct {
					ID string `json:"id"`
				} `json:"node"`
			} `json:"internalControlEdge"`
		} `json:"createInternalControl"`
	}

	err := client.Execute(
		`
		mutation($input: CreateInternalControlInput!) {
			createInternalControl(input: $input) {
				internalControlEdge { node { id } }
			}
		}
		`,
		map[string]any{
			"input": map[string]any{
				"organizationId":  client.GetOrganizationID().String(),
				"name":            factory.SafeName("Internal control"),
				"category":        "POLICY",
				"evidenceCadence": "P1M",
				"testingCadence":  "P2M",
				"ownerId":         ownerID,
				"reviewerId":      reviewerID,
			},
		},
		&result,
	)
	require.NoError(t, err)

	return result.CreateInternalControl.InternalControlEdge.Node.ID
}

func createUpcomingObligation(t *testing.T, client *testutil.Client, ownerID string, dueDate time.Time, status string) string {
	t.Helper()

	var result struct {
		CreateObligation struct {
			ObligationEdge struct {
				Node struct {
					ID string `json:"id"`
				} `json:"node"`
			} `json:"obligationEdge"`
		} `json:"createObligation"`
	}

	err := client.Execute(
		`
		mutation($input: CreateObligationInput!) {
			createObligation(input: $input) {
				obligationEdge { node { id } }
			}
		}
		`,
		map[string]any{
			"input": map[string]any{
				"organizationId": client.GetOrganizationID().String(),
				"area":           factory.SafeName("Data protection"),
				"requirement":    "Keep a record of processing activities",
				"ownerId":        ownerID,
				"dueDate":        dueDate.Format(time.RFC3339),
				"status":         status,
				"type":           "LEGAL",
			},
		},
		&result,
	)
	require.NoError(t, err)

	return result.CreateObligation.ObligationEdge.Node.ID
}

func createUpcomingFinding(
	t *testing.T,
	client *testutil.Client,
	ownerID string,
	dueDate time.Time,
	status string,
) string {
	t.Helper()

	var result struct {
		CreateFinding struct {
			FindingEdge struct {
				Node struct {
					ID string `json:"id"`
				} `json:"node"`
			} `json:"findingEdge"`
		} `json:"createFinding"`
	}

	err := client.Execute(
		`
		mutation($input: CreateFindingInput!) {
			createFinding(input: $input) {
				findingEdge { node { id } }
			}
		}
		`,
		map[string]any{
			"input": map[string]any{
				"organizationId": client.GetOrganizationID().String(),
				"kind":           "OBSERVATION",
				"title":          factory.SafeName("Finding"),
				"ownerId":        ownerID,
				"dueDate":        dueDate.Format(time.RFC3339),
				"status":         status,
				"priority":       "HIGH",
			},
		},
		&result,
	)
	require.NoError(t, err)

	return result.CreateFinding.FindingEdge.Node.ID
}

func createUpcomingProcessingActivity(t *testing.T, client *testutil.Client, dpoID string, nextReviewDate time.Time) string {
	t.Helper()

	var result struct {
		CreateProcessingActivity struct {
			ProcessingActivityEdge struct {
				Node struct {
					ID string `json:"id"`
				} `json:"node"`
			} `json:"processingActivityEdge"`
		} `json:"createProcessingActivity"`
	}

	err := client.Execute(
		`
		mutation($input: CreateProcessingActivityInput!) {
			createProcessingActivity(input: $input) {
				processingActivityEdge { node { id } }
			}
		}
		`,
		map[string]any{
			"input": map[string]any{
				"organizationId":                       client.GetOrganizationID().String(),
				"name":                                 factory.SafeName("Payroll"),
				"specialOrCriminalData":                "NO",
				"lawfulBasis":                          "CONTRACTUAL_NECESSITY",
				"internationalTransfers":               false,
				"dataProtectionImpactAssessmentNeeded": "NOT_NEEDED",
				"transferImpactAssessmentNeeded":       "NOT_NEEDED",
				"role":                                 "CONTROLLER",
				"nextReviewDate":                       nextReviewDate.Format(time.RFC3339),
				"dataProtectionOfficerId":              dpoID,
			},
		},
		&result,
	)
	require.NoError(t, err)

	return result.CreateProcessingActivity.ProcessingActivityEdge.Node.ID
}

func createUpcomingAiSystem(
	t *testing.T,
	client *testutil.Client,
	ownerID string,
	nextReviewDate time.Time,
	status string,
) string {
	t.Helper()

	var result struct {
		CreateAiSystem struct {
			AiSystemEdge struct {
				Node struct {
					ID string `json:"id"`
				} `json:"node"`
			} `json:"aiSystemEdge"`
		} `json:"createAiSystem"`
	}

	err := client.Execute(
		`
		mutation($input: CreateAiSystemInput!) {
			createAiSystem(input: $input) {
				aiSystemEdge { node { id } }
			}
		}
		`,
		map[string]any{
			"input": map[string]any{
				"organizationId":     client.GetOrganizationID().String(),
				"name":               factory.SafeName("Support assistant"),
				"status":             status,
				"riskClassification": "LIMITED",
				"ownerId":            ownerID,
				"nextReviewDate":     nextReviewDate.Format(time.RFC3339),
			},
		},
		&result,
	)
	require.NoError(t, err)

	return result.CreateAiSystem.AiSystemEdge.Node.ID
}

func internalControlDueDates(t *testing.T, client *testutil.Client, internalControlID string) (time.Time, time.Time) {
	t.Helper()

	var result struct {
		Node struct {
			NextEvidenceDue *time.Time `json:"nextEvidenceDue"`
			NextTestDue     *time.Time `json:"nextTestDue"`
		} `json:"node"`
	}

	err := client.Execute(
		`
		query($id: ID!) {
			node(id: $id) {
				... on InternalControl {
					nextEvidenceDue
					nextTestDue
				}
			}
		}
		`,
		map[string]any{"id": internalControlID},
		&result,
	)
	require.NoError(t, err)
	require.NotNil(t, result.Node.NextEvidenceDue)
	require.NotNil(t, result.Node.NextTestDue)

	return *result.Node.NextEvidenceDue, *result.Node.NextTestDue
}

func TestUpcomingItem_Sources(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	ownerProfileID := owner.GetProfileID().String()
	otherProfileID := factory.CreateUser(owner)

	overdueTaskID := createUpcomingTask(t, owner, ownerProfileID, upcomingDay(-5), "TODO")
	soonTaskID := createUpcomingTask(t, owner, ownerProfileID, upcomingDay(3), "IN_PROGRESS")
	doneTaskID := createUpcomingTask(t, owner, ownerProfileID, upcomingDay(2), "DONE")
	canceledTaskID := createUpcomingTask(t, owner, ownerProfileID, upcomingDay(2), "CANCELED")
	otherTaskID := createUpcomingTask(t, owner, otherProfileID, upcomingDay(2), "TODO")
	laterTaskID := createUpcomingTask(t, owner, ownerProfileID, upcomingDay(120), "TODO")

	evidenceControlID := createUpcomingInternalControl(t, owner, ownerProfileID, otherProfileID)
	testControlID := createUpcomingInternalControl(t, owner, otherProfileID, ownerProfileID)
	nextEvidenceDue, _ := internalControlDueDates(t, owner, evidenceControlID)
	_, nextTestDue := internalControlDueDates(t, owner, testControlID)

	obligationID := createUpcomingObligation(t, owner, ownerProfileID, upcomingDay(10), "NON_COMPLIANT")
	compliantObligationID := createUpcomingObligation(t, owner, ownerProfileID, upcomingDay(10), "COMPLIANT")
	openFindingID := createUpcomingFinding(t, owner, ownerProfileID, upcomingDay(-1), "OPEN")
	closedFindingID := createUpcomingFinding(t, owner, ownerProfileID, upcomingDay(-1), "CLOSED")
	mitigatedFindingID := createUpcomingFinding(t, owner, ownerProfileID, upcomingDay(4), "MITIGATED")
	processingActivityID := createUpcomingProcessingActivity(t, owner, ownerProfileID, upcomingDay(20))
	aiSystemID := createUpcomingAiSystem(t, owner, ownerProfileID, upcomingDay(30), "ACTIVE")
	decommissionedAiSystemID := createUpcomingAiSystem(t, owner, ownerProfileID, upcomingDay(30), "DECOMMISSIONED")

	approvalDocumentID, _ := createTestDocument(t, owner)
	requestDocumentApproval(t, owner, approvalDocumentID, []string{ownerProfileID})

	signatureDocumentID, _ := createTestDocument(t, owner)
	approveTestDocument(t, owner, signatureDocumentID)
	requestDocumentSignature(t, owner, latestDocumentVersionID(t, owner, signatureDocumentID), ownerProfileID)

	list := listUpcomingItems(t, owner, nil)
	assert.False(t, list.Capped)

	t.Run(
		"lists each source with its date and type",
		func(t *testing.T) {
			t.Parallel()

			tests := []struct {
				itemType string
				recordID string
				typename string
				date     time.Time
				status   string
			}{
				{"TASK_DEADLINE", overdueTaskID, "Task", upcomingDay(-5), "TODO"},
				{"TASK_DEADLINE", soonTaskID, "Task", upcomingDay(3), "IN_PROGRESS"},
				{"EVIDENCE_DUE", evidenceControlID, "InternalControl", nextEvidenceDue, "NOT_IMPLEMENTED"},
				{"CONTROL_TEST_DUE", testControlID, "InternalControl", nextTestDue, "NOT_IMPLEMENTED"},
				{"OBLIGATION_DUE", obligationID, "Obligation", upcomingDay(10), "NON_COMPLIANT"},
				{"FINDING_DUE", openFindingID, "Finding", upcomingDay(-1), "OPEN"},
				{"PROCESSING_ACTIVITY_REVIEW", processingActivityID, "ProcessingActivity", upcomingDay(20), ""},
				{"AI_SYSTEM_REVIEW", aiSystemID, "AiSystem", upcomingDay(30), "ACTIVE"},
				{"DOCUMENT_APPROVAL", approvalDocumentID, "Document", time.Time{}, "PENDING"},
				{"DOCUMENT_SIGNATURE", signatureDocumentID, "Document", time.Time{}, "REQUESTED"},
			}

			for _, tt := range tests {
				item := findUpcomingItem(list.Items, tt.itemType, tt.recordID)
				if !assert.NotNil(t, item, "%s item for %s is missing", tt.itemType, tt.recordID) {
					continue
				}

				assert.Equal(t, tt.typename, item.Record.Typename)
				assert.NotEmpty(t, item.Title)

				if !tt.date.IsZero() {
					assert.True(t, tt.date.Equal(item.Date), "%s date: want %s, got %s", tt.itemType, tt.date, item.Date)
				}

				if tt.status == "" {
					assert.Nil(t, item.Status)
				} else if assert.NotNil(t, item.Status) {
					assert.Equal(t, tt.status, *item.Status)
				}
			}
		},
	)

	t.Run(
		"skips closed records and the items of other members",
		func(t *testing.T) {
			t.Parallel()

			ids := upcomingRecordIDs(list.Items)

			for _, id := range []string{
				doneTaskID,
				canceledTaskID,
				otherTaskID,
				closedFindingID,
				mitigatedFindingID,
				decommissionedAiSystemID,
				compliantObligationID,
			} {
				assert.NotContains(t, ids, id)
			}

			assert.Nil(t, findUpcomingItem(list.Items, "CONTROL_TEST_DUE", evidenceControlID))
			assert.Nil(t, findUpcomingItem(list.Items, "EVIDENCE_DUE", testControlID))
		},
	)

	t.Run(
		"puts requests waiting for a decision first, then sorts by date",
		func(t *testing.T) {
			t.Parallel()

			require.GreaterOrEqual(t, len(list.Items), 2)
			assert.ElementsMatch(
				t,
				[]string{"DOCUMENT_APPROVAL", "DOCUMENT_SIGNATURE"},
				[]string{list.Items[0].Type, list.Items[1].Type},
			)

			dated := make([]time.Time, 0, len(list.Items))
			for _, item := range list.Items[2:] {
				dated = append(dated, item.Date)
			}

			testutil.AssertTimesOrderedAscending(t, dated, "date")
		},
	)

	t.Run(
		"keeps items beyond 90 days out of the default window",
		func(t *testing.T) {
			t.Parallel()

			assert.NotContains(t, upcomingRecordIDs(list.Items), laterTaskID)

			wide := listUpcomingItems(
				t,
				owner,
				map[string]any{
					"types": []string{"TASK_DEADLINE"},
					"to":    upcomingDay(150).Format(time.RFC3339),
				},
			)
			assert.Contains(t, upcomingRecordIDs(wide.Items), laterTaskID)
		},
	)

	t.Run(
		"drops overdue items after the start of the window",
		func(t *testing.T) {
			t.Parallel()

			window := listUpcomingItems(
				t,
				owner,
				map[string]any{
					"types": []string{"TASK_DEADLINE", "FINDING_DUE"},
					"from":  upcomingDay(0).Format(time.RFC3339),
					"to":    upcomingDay(7).Format(time.RFC3339),
				},
			)

			ids := upcomingRecordIDs(window.Items)
			assert.Equal(t, []string{soonTaskID}, ids)
		},
	)

	t.Run(
		"filters by type",
		func(t *testing.T) {
			t.Parallel()

			filtered := listUpcomingItems(t, owner, map[string]any{"types": []string{"FINDING_DUE", "AI_SYSTEM_REVIEW"}})

			for _, item := range filtered.Items {
				assert.Contains(t, []string{"FINDING_DUE", "AI_SYSTEM_REVIEW"}, item.Type)
			}

			assert.NotNil(t, findUpcomingItem(filtered.Items, "FINDING_DUE", openFindingID))
			assert.NotNil(t, findUpcomingItem(filtered.Items, "AI_SYSTEM_REVIEW", aiSystemID))
		},
	)

	t.Run(
		"rejects a window that ends before it starts",
		func(t *testing.T) {
			t.Parallel()

			_, err := owner.Do(
				upcomingItemsQuery,
				upcomingItemsVariables(
					owner,
					map[string]any{
						"from": upcomingDay(5).Format(time.RFC3339),
						"to":   upcomingDay(1).Format(time.RFC3339),
					},
				),
			)
			testutil.RequireErrorCode(t, err, "INVALID")
		},
	)
}

func TestUpcomingItem_OtherMembers(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	admin := testutil.NewClientInOrg(t, testutil.RoleAdmin, owner)
	viewer := testutil.NewClientInOrg(t, testutil.RoleViewer, owner)

	viewerTaskID := createUpcomingTask(t, owner, viewer.GetProfileID().String(), upcomingDay(1), "TODO")
	adminTaskID := createUpcomingTask(t, owner, admin.GetProfileID().String(), upcomingDay(1), "TODO")

	t.Run(
		"a viewer sees their own items",
		func(t *testing.T) {
			t.Parallel()

			own := listUpcomingItems(t, viewer, nil)
			ids := upcomingRecordIDs(own.Items)
			assert.Contains(t, ids, viewerTaskID)
			assert.NotContains(t, ids, adminTaskID)

			named := listUpcomingItems(t, viewer, map[string]any{"assigneeId": viewer.GetProfileID().String()})
			assert.Equal(t, ids, upcomingRecordIDs(named.Items))
		},
	)

	t.Run(
		"a viewer cannot list another member's items",
		func(t *testing.T) {
			t.Parallel()

			_, err := viewer.Do(
				upcomingItemsQuery,
				upcomingItemsVariables(viewer, map[string]any{"assigneeId": admin.GetProfileID().String()}),
			)
			testutil.RequireForbiddenError(t, err, "viewer cannot list another member's items")
		},
	)

	t.Run(
		"an admin lists another member's items",
		func(t *testing.T) {
			t.Parallel()

			others := listUpcomingItems(t, admin, map[string]any{"assigneeId": viewer.GetProfileID().String()})
			ids := upcomingRecordIDs(others.Items)
			assert.Contains(t, ids, viewerTaskID)
			assert.NotContains(t, ids, adminTaskID)
		},
	)
}

func TestUpcomingItem_AuditorGetsNoTaskItems(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	auditor := testutil.NewClientInOrg(t, testutil.RoleAuditor, owner)
	auditorProfileID := auditor.GetProfileID().String()

	taskID := createUpcomingTask(t, owner, auditorProfileID, upcomingDay(2), "TODO")
	findingID := createUpcomingFinding(t, owner, auditorProfileID, upcomingDay(2), "OPEN")

	list := listUpcomingItems(t, auditor, nil)
	ids := upcomingRecordIDs(list.Items)
	assert.Contains(t, ids, findingID)
	assert.NotContains(t, ids, taskID)

	tasksOnly := listUpcomingItems(t, auditor, map[string]any{"types": []string{"TASK_DEADLINE"}})
	assert.Empty(t, tasksOnly.Items)
}

func TestUpcomingItem_TenantIsolation(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	otherOwner := testutil.NewClient(t, testutil.RoleOwner)

	taskID := createUpcomingTask(t, owner, owner.GetProfileID().String(), upcomingDay(1), "TODO")

	t.Run(
		"another organization cannot read the list",
		func(t *testing.T) {
			t.Parallel()

			_, err := otherOwner.Do(upcomingItemsQuery, upcomingItemsVariables(owner, nil))
			require.Error(t, err)
		},
	)

	t.Run(
		"a member of another organization cannot be listed",
		func(t *testing.T) {
			t.Parallel()

			_, err := otherOwner.Do(
				upcomingItemsQuery,
				upcomingItemsVariables(otherOwner, map[string]any{"assigneeId": owner.GetProfileID().String()}),
			)
			testutil.RequireErrorCode(t, err, "NOT_FOUND")
		},
	)

	t.Run(
		"another organization's list stays empty",
		func(t *testing.T) {
			t.Parallel()

			list := listUpcomingItems(t, otherOwner, nil)
			assert.NotContains(t, upcomingRecordIDs(list.Items), taskID)
		},
	)
}
