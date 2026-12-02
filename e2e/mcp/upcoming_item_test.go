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

type (
	mcpUpcomingItem struct {
		Type     string    `json:"type"`
		Date     time.Time `json:"date"`
		Title    string    `json:"title"`
		Status   *string   `json:"status"`
		RecordID string    `json:"record_id"`
	}

	mcpUpcomingItems struct {
		Items  []mcpUpcomingItem `json:"items"`
		Capped bool              `json:"capped"`
	}
)

func createTaskWithDeadline(t *testing.T, owner *testutil.Client, assigneeID string, deadline time.Time) string {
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

	err := owner.Execute(
		`
		mutation($input: CreateTaskInput!) {
			createTask(input: $input) {
				taskEdge { node { id } }
			}
		}
		`,
		map[string]any{
			"input": map[string]any{
				"organizationId": owner.GetOrganizationID().String(),
				"name":           factory.SafeName("Task"),
				"priority":       "MEDIUM",
				"assignedToId":   assigneeID,
				"deadline":       deadline.Format(time.RFC3339),
			},
		},
		&result,
	)
	require.NoError(t, err)

	return result.CreateTask.TaskEdge.Node.ID
}

func findMCPUpcomingItem(items []mcpUpcomingItem, itemType string, recordID string) *mcpUpcomingItem {
	for i := range items {
		if items[i].Type == itemType && items[i].RecordID == recordID {
			return &items[i]
		}
	}

	return nil
}

func TestMCP_UpcomingItems(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	viewer := testutil.NewClientInOrg(t, testutil.RoleViewer, owner)
	mc := testutil.NewMCPClient(t, owner)
	orgID := owner.GetOrganizationID().String()

	now := time.Now().UTC()
	deadline := time.Date(now.Year(), now.Month(), now.Day()+4, 0, 0, 0, 0, time.UTC)

	ownerTaskID := createTaskWithDeadline(t, owner, owner.GetProfileID().String(), deadline)
	viewerTaskID := createTaskWithDeadline(t, owner, viewer.GetProfileID().String(), deadline)

	var document struct {
		Document struct {
			ID string `json:"id"`
		} `json:"document"`
	}
	mc.CallToolInto(
		"addDocument",
		map[string]any{
			"organization_id":      orgID,
			"title":                factory.SafeName("Access control policy"),
			"content":              proseMirrorDoc("Body content"),
			"classification":       "INTERNAL",
			"document_type":        "POLICY",
			"default_approver_ids": []string{owner.GetProfileID().String()},
		},
		&document,
	)
	mc.CallToolInto(
		"publishDocument",
		map[string]any{
			"document_id": document.Document.ID,
			"minor":       false,
			"changelog":   "Initial major",
		},
		&struct{}{},
	)

	t.Run(
		"lists the caller's items",
		func(t *testing.T) {
			t.Parallel()

			var result mcpUpcomingItems
			mc.CallToolInto(
				"listUpcomingItems",
				map[string]any{"organization_id": orgID},
				&result,
			)

			item := findMCPUpcomingItem(result.Items, "TASK_DEADLINE", ownerTaskID)
			require.NotNil(t, item)
			assert.True(t, deadline.Equal(item.Date))
			assert.NotEmpty(t, item.Title)
			require.NotNil(t, item.Status)
			assert.Equal(t, "TODO", *item.Status)
			assert.False(t, result.Capped)
			assert.Nil(t, findMCPUpcomingItem(result.Items, "TASK_DEADLINE", viewerTaskID))

			approval := findMCPUpcomingItem(result.Items, "DOCUMENT_APPROVAL", document.Document.ID)
			require.NotNil(t, approval)
			assert.Equal(t, "DOCUMENT_APPROVAL", result.Items[0].Type)
			require.NotNil(t, approval.Status)
			assert.Equal(t, "PENDING", *approval.Status)
		},
	)

	t.Run(
		"lists another member's items for an owner",
		func(t *testing.T) {
			t.Parallel()

			var result mcpUpcomingItems
			mc.CallToolInto(
				"listUpcomingItems",
				map[string]any{
					"organization_id": orgID,
					"assignee_id":     viewer.GetProfileID().String(),
					"types":           []string{"TASK_DEADLINE"},
				},
				&result,
			)

			assert.NotNil(t, findMCPUpcomingItem(result.Items, "TASK_DEADLINE", viewerTaskID))
			assert.Nil(t, findMCPUpcomingItem(result.Items, "TASK_DEADLINE", ownerTaskID))
		},
	)

	t.Run(
		"applies the window",
		func(t *testing.T) {
			t.Parallel()

			var result mcpUpcomingItems
			mc.CallToolInto(
				"listUpcomingItems",
				map[string]any{
					"organization_id": orgID,
					"from":            deadline.AddDate(0, 0, 1).Format(time.RFC3339),
					"to":              deadline.AddDate(0, 0, 30).Format(time.RFC3339),
				},
				&result,
			)

			assert.Nil(t, findMCPUpcomingItem(result.Items, "TASK_DEADLINE", ownerTaskID))
		},
	)

	t.Run(
		"keeps only the kinds the token's scopes allow",
		func(t *testing.T) {
			t.Parallel()

			orgOnly := testutil.NewMCPClientWithAccessToken(
				t,
				owner,
				owner.CreateOAuth2AccessToken("e2e-upcoming-org", []string{"v1:org:read"}),
			)

			var orgResult mcpUpcomingItems
			orgOnly.CallToolInto(
				"listUpcomingItems",
				map[string]any{"organization_id": orgID},
				&orgResult,
			)

			assert.Nil(t, findMCPUpcomingItem(orgResult.Items, "TASK_DEADLINE", ownerTaskID))
			assert.Nil(t, findMCPUpcomingItem(orgResult.Items, "DOCUMENT_APPROVAL", document.Document.ID))

			withTasks := testutil.NewMCPClientWithAccessToken(
				t,
				owner,
				owner.CreateOAuth2AccessToken("e2e-upcoming-tasks", []string{"v1:org:read", "v1:task:read"}),
			)

			var taskResult mcpUpcomingItems
			withTasks.CallToolInto(
				"listUpcomingItems",
				map[string]any{"organization_id": orgID},
				&taskResult,
			)

			assert.NotNil(t, findMCPUpcomingItem(taskResult.Items, "TASK_DEADLINE", ownerTaskID))
		},
	)

	t.Run(
		"refuses another member's items to a viewer",
		func(t *testing.T) {
			t.Parallel()

			viewerMC := testutil.NewMCPClient(t, viewer)

			msg := viewerMC.CallToolExpectToolError(
				"listUpcomingItems",
				map[string]any{
					"organization_id": orgID,
					"assignee_id":     owner.GetProfileID().String(),
				},
			)
			assert.Contains(t, msg, "permission denied")
		},
	)
}
