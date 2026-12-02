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
	"go.probo.inc/probo/e2e/internal/testutil"
)

type mcpImportRisksResult struct {
	Risks []struct {
		ID          string `json:"id"`
		ReferenceID string `json:"reference_id"`
		Name        string `json:"name"`
		Category    string `json:"category"`
	} `json:"risks"`
	Errors []struct {
		Row     int    `json:"row"`
		Field   string `json:"field"`
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"errors"`
}

func TestMCP_Risk_Import(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	mc := testutil.NewMCPClient(t, owner)
	orgID := owner.GetOrganizationID().String()

	rows := []map[string]any{
		{"name": "Cloud region outage", "category": "Availability", "description": "Acme Cloud is down for a day"},
		{"name": "Phishing of an administrator", "category": "Security", "note": "Reviewed by Jane Doe"},
	}

	var checked mcpImportRisksResult
	mc.CallToolInto("importRisks", map[string]any{"organization_id": orgID, "risks": rows, "dry_run": true}, &checked)
	assert.Empty(t, checked.Errors)
	assert.Empty(t, checked.Risks)

	var invalid mcpImportRisksResult
	mc.CallToolInto(
		"importRisks",
		map[string]any{
			"organization_id": orgID,
			"risks":           []map[string]any{rows[0], {"name": "Vendor lock-in", "category": ""}},
		},
		&invalid,
	)
	assert.Empty(t, invalid.Risks)
	require.Len(t, invalid.Errors, 1)
	assert.Equal(t, 2, invalid.Errors[0].Row)
	assert.Equal(t, "category", invalid.Errors[0].Field)
	assert.Equal(t, "REQUIRED", invalid.Errors[0].Code)

	var imported mcpImportRisksResult
	mc.CallToolInto("importRisks", map[string]any{"organization_id": orgID, "risks": rows}, &imported)
	assert.Empty(t, imported.Errors)
	require.Len(t, imported.Risks, 2)
	assert.Equal(t, "Cloud region outage", imported.Risks[0].Name)
	assert.Equal(t, "Phishing of an administrator", imported.Risks[1].Name)
	assert.Regexp(t, `^RSK-\d{3,}$`, imported.Risks[0].ReferenceID)

	var listed struct {
		Risks []struct {
			ID string `json:"id"`
		} `json:"risks"`
	}
	mc.CallToolInto("listRisks", map[string]any{"organization_id": orgID}, &listed)
	assert.Len(t, listed.Risks, 2)
}

func TestMCP_Risk_ImportOtherOrganization(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	other := testutil.NewClient(t, testutil.RoleOwner)
	otherMCP := testutil.NewMCPClient(t, other)

	msg := otherMCP.CallToolExpectToolError(
		"importRisks",
		map[string]any{
			"organization_id": owner.GetOrganizationID().String(),
			"risks":           []map[string]any{{"name": "Cloud region outage", "category": "Availability"}},
		},
	)
	assert.NotEmpty(t, msg)
}
