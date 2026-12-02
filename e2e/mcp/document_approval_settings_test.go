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

type (
	mcpDocumentApprovalSettings struct {
		OrganizationID    string  `json:"organization_id"`
		BlockSelfApproval bool    `json:"block_self_approval"`
		RequireApproval   bool    `json:"require_approval"`
		MinimumApprovers  int     `json:"minimum_approvers"`
		UpdatedAt         *string `json:"updated_at"`
	}

	mcpDocumentApprovalSettingsOutput struct {
		DocumentApprovalSettings mcpDocumentApprovalSettings `json:"document_approval_settings"`
	}

	mcpPublishDocumentActorsOutput struct {
		DocumentVersion struct {
			Status        string  `json:"status"`
			PublishedByID *string `json:"published_by_id"`
		} `json:"document_version"`
		ApprovalQuorum *struct {
			RequestedByID *string `json:"requested_by_id"`
		} `json:"approval_quorum"`
	}
)

func TestMCP_DocumentApprovalSettings(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	mc := testutil.NewMCPClient(t, owner)
	orgID := owner.GetOrganizationID().String()
	ownerProfileID := owner.GetProfileID().String()

	addDocument := func(defaultApproverIDs []string) string {
		input := map[string]any{
			"organization_id": orgID,
			"title":           factory.SafeName("Policy"),
			"content":         proseMirrorDoc("Body content"),
			"classification":  "INTERNAL",
			"document_type":   "POLICY",
		}
		if defaultApproverIDs != nil {
			input["default_approver_ids"] = defaultApproverIDs
		}

		var addResult struct {
			Document struct {
				ID string `json:"id"`
			} `json:"document"`
		}
		mc.CallToolInto("addDocument", input, &addResult)
		require.NotEmpty(t, addResult.Document.ID)

		return addResult.Document.ID
	}

	var defaults mcpDocumentApprovalSettingsOutput
	mc.CallToolInto(
		"getDocumentApprovalSettings",
		map[string]any{"organization_id": orgID},
		&defaults,
	)
	assert.Equal(t, orgID, defaults.DocumentApprovalSettings.OrganizationID)
	assert.False(t, defaults.DocumentApprovalSettings.BlockSelfApproval)
	assert.False(t, defaults.DocumentApprovalSettings.RequireApproval)
	assert.Equal(t, 1, defaults.DocumentApprovalSettings.MinimumApprovers)
	assert.Nil(t, defaults.DocumentApprovalSettings.UpdatedAt)

	var directPublish mcpPublishDocumentActorsOutput
	mc.CallToolInto(
		"publishDocument",
		map[string]any{
			"document_id": addDocument(nil),
			"minor":       false,
			"changelog":   "Initial major",
		},
		&directPublish,
	)
	assert.Equal(t, "PUBLISHED", directPublish.DocumentVersion.Status)
	require.NotNil(t, directPublish.DocumentVersion.PublishedByID)
	assert.Equal(t, ownerProfileID, *directPublish.DocumentVersion.PublishedByID)

	var approvalRequest mcpPublishDocumentActorsOutput
	mc.CallToolInto(
		"publishDocument",
		map[string]any{
			"document_id": addDocument([]string{ownerProfileID}),
			"minor":       false,
			"changelog":   "Initial major",
		},
		&approvalRequest,
	)
	assert.Equal(t, "PENDING_APPROVAL", approvalRequest.DocumentVersion.Status)
	require.NotNil(t, approvalRequest.ApprovalQuorum)
	require.NotNil(t, approvalRequest.ApprovalQuorum.RequestedByID)
	assert.Equal(t, ownerProfileID, *approvalRequest.ApprovalQuorum.RequestedByID)

	var updated mcpDocumentApprovalSettingsOutput
	mc.CallToolInto(
		"updateDocumentApprovalSettings",
		map[string]any{
			"organization_id":   orgID,
			"require_approval":  true,
			"minimum_approvers": 2,
		},
		&updated,
	)
	assert.False(t, updated.DocumentApprovalSettings.BlockSelfApproval)
	assert.True(t, updated.DocumentApprovalSettings.RequireApproval)
	assert.Equal(t, 2, updated.DocumentApprovalSettings.MinimumApprovers)
	assert.NotNil(t, updated.DocumentApprovalSettings.UpdatedAt)

	var current mcpDocumentApprovalSettingsOutput
	mc.CallToolInto(
		"getDocumentApprovalSettings",
		map[string]any{"organization_id": orgID},
		&current,
	)
	assert.Equal(t, updated.DocumentApprovalSettings, current.DocumentApprovalSettings)

	minorErr := mc.CallToolExpectToolError(
		"publishDocument",
		map[string]any{
			"document_id": addDocument(nil),
			"minor":       true,
			"changelog":   "Minor release",
		},
	)
	assert.Contains(t, minorErr, "approval is required: publish with approvers")

	shortListErr := mc.CallToolExpectToolError(
		"publishDocument",
		map[string]any{
			"document_id": addDocument([]string{ownerProfileID}),
			"minor":       false,
			"changelog":   "Initial major",
		},
	)
	assert.Contains(t, shortListErr, "at least 2 approvers are required")
}
