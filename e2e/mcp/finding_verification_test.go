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

func TestMCP_Finding_Verify(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	mc := testutil.NewMCPClient(t, owner)
	orgID := owner.GetOrganizationID().String()
	yesterday := time.Now().AddDate(0, 0, -1).UTC().Format(time.DateOnly) + "T00:00:00Z"

	var added struct {
		Finding struct {
			ID string `json:"id"`
		} `json:"finding"`
	}
	mc.CallToolInto("addFinding", map[string]any{
		"organization_id": orgID,
		"kind":            "MAJOR_NONCONFORMITY",
		"title":           factory.SafeName("Leaver access"),
		"owner_id":        factory.CreateUser(owner),
		"status":          "MITIGATED",
		"due_date":        yesterday,
	}, &added)
	require.NotEmpty(t, added.Finding.ID)

	// Closing a nonconformity through updateFinding is refused.
	message := mc.CallToolExpectToolError("updateFinding", map[string]any{
		"id":     added.Finding.ID,
		"status": "CLOSED",
	})
	assert.NotEmpty(t, message)

	var overdue struct {
		Findings []struct {
			ID string `json:"id"`
		} `json:"findings"`
	}
	mc.CallToolInto("listFindings", map[string]any{
		"organization_id": orgID,
		"filter":          map[string]any{"overdue": true},
	}, &overdue)
	assert.Empty(t, overdue.Findings, "a MITIGATED finding is not overdue")

	var verified struct {
		Finding struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"finding"`
	}
	mc.CallToolInto("verifyFinding", map[string]any{
		"id":     added.Finding.ID,
		"result": "NOT_EFFECTIVE",
		"notes":  "Two leavers still had access.",
	}, &verified)
	assert.Equal(t, "IN_PROGRESS", verified.Finding.Status)

	mc.CallToolInto("listFindings", map[string]any{
		"organization_id": orgID,
		"filter":          map[string]any{"overdue": true},
	}, &overdue)
	require.Len(t, overdue.Findings, 1, "back in progress and past its due date")
	assert.Equal(t, added.Finding.ID, overdue.Findings[0].ID)

	mc.CallToolInto("verifyFinding", map[string]any{
		"id":     added.Finding.ID,
		"result": "EFFECTIVE",
		"notes":  "Re-sampled after the fix; no access left.",
	}, &verified)
	assert.Equal(t, "CLOSED", verified.Finding.Status)

	var listed struct {
		Verifications []struct {
			VerifierID string `json:"verifier_id"`
			Result     string `json:"result"`
			Notes      string `json:"notes"`
		} `json:"verifications"`
	}
	mc.CallToolInto("listFindingVerifications", map[string]any{
		"finding_id": added.Finding.ID,
	}, &listed)
	require.Len(t, listed.Verifications, 2)
	assert.Equal(t, "EFFECTIVE", listed.Verifications[0].Result)
	assert.Equal(t, "NOT_EFFECTIVE", listed.Verifications[1].Result)
	assert.Equal(t, owner.GetProfileID().String(), listed.Verifications[0].VerifierID)
}
