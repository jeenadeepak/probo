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
	"go.probo.inc/probo/pkg/coredata"
)

type mcpAuditLogRetention struct {
	OrganizationID             string  `json:"organization_id"`
	Mode                       string  `json:"mode"`
	RetentionDays              *int    `json:"retention_days"`
	EffectiveRetentionDays     *int    `json:"effective_retention_days"`
	ServerDefaultRetentionDays *int    `json:"server_default_retention_days"`
	MaxRetentionDays           *int    `json:"max_retention_days"`
	MinRetentionDays           int     `json:"min_retention_days"`
	MaxSelectableRetentionDays int     `json:"max_selectable_retention_days"`
	Cutoff                     *string `json:"cutoff"`
	ExpiredEntryCount          int     `json:"expired_entry_count"`
	UpdatedAt                  *string `json:"updated_at"`
	UpdatedByProfileID         *string `json:"updated_by_profile_id"`
}

func TestMCP_AuditLogRetention(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	mc := testutil.NewMCPClient(t, owner)
	orgID := owner.GetOrganizationID().String()

	factory.SeedAuditLogEntry(
		t,
		owner.GetOrganizationID(),
		"iam:organization:get",
		coredata.AuditLogActorTypeUser,
		"{}",
		time.Now().Add(-400*24*time.Hour),
	)

	var got struct {
		AuditLogRetention mcpAuditLogRetention `json:"audit_log_retention"`
	}

	mc.CallToolInto("getAuditLogRetention", map[string]any{"organization_id": orgID}, &got)
	assert.Equal(t, orgID, got.AuditLogRetention.OrganizationID)
	assert.Equal(t, "SERVER_DEFAULT", got.AuditLogRetention.Mode)
	require.NotNil(t, got.AuditLogRetention.EffectiveRetentionDays)
	assert.Equal(t, 90, *got.AuditLogRetention.EffectiveRetentionDays)
	require.NotNil(t, got.AuditLogRetention.ServerDefaultRetentionDays)
	assert.Equal(t, 90, *got.AuditLogRetention.ServerDefaultRetentionDays)
	assert.Nil(t, got.AuditLogRetention.MaxRetentionDays)
	assert.Equal(t, 30, got.AuditLogRetention.MinRetentionDays)
	assert.Equal(t, 3650, got.AuditLogRetention.MaxSelectableRetentionDays)
	assert.NotNil(t, got.AuditLogRetention.Cutoff)
	assert.Equal(t, 1, got.AuditLogRetention.ExpiredEntryCount)
	assert.Nil(t, got.AuditLogRetention.UpdatedAt)

	var preview struct {
		EffectiveRetentionDays *int    `json:"effective_retention_days"`
		Cutoff                 *string `json:"cutoff"`
		EntryCount             int     `json:"entry_count"`
	}

	mc.CallToolInto(
		"previewAuditLogRetention",
		map[string]any{
			"organization_id": orgID,
			"mode":            "DELETE_AFTER",
			"retention_days":  730,
		},
		&preview,
	)
	require.NotNil(t, preview.EffectiveRetentionDays)
	assert.Equal(t, 730, *preview.EffectiveRetentionDays)
	assert.NotNil(t, preview.Cutoff)
	assert.Equal(t, 0, preview.EntryCount)

	var updated struct {
		AuditLogRetention mcpAuditLogRetention `json:"audit_log_retention"`
	}

	mc.CallToolInto(
		"updateAuditLogRetention",
		map[string]any{
			"organization_id": orgID,
			"mode":            "DELETE_AFTER",
			"retention_days":  730,
		},
		&updated,
	)
	assert.Equal(t, "DELETE_AFTER", updated.AuditLogRetention.Mode)
	require.NotNil(t, updated.AuditLogRetention.RetentionDays)
	assert.Equal(t, 730, *updated.AuditLogRetention.RetentionDays)
	assert.Equal(t, 0, updated.AuditLogRetention.ExpiredEntryCount)
	assert.NotNil(t, updated.AuditLogRetention.UpdatedAt)
	require.NotNil(t, updated.AuditLogRetention.UpdatedByProfileID)
	assert.Equal(t, owner.GetProfileID().String(), *updated.AuditLogRetention.UpdatedByProfileID)

	var keptAll struct {
		AuditLogRetention mcpAuditLogRetention `json:"audit_log_retention"`
	}

	mc.CallToolInto(
		"updateAuditLogRetention",
		map[string]any{
			"organization_id": orgID,
			"mode":            "KEEP_ALL",
		},
		&keptAll,
	)
	assert.Equal(t, "KEEP_ALL", keptAll.AuditLogRetention.Mode)
	assert.Nil(t, keptAll.AuditLogRetention.EffectiveRetentionDays)
	assert.Nil(t, keptAll.AuditLogRetention.Cutoff)

	msg := mc.CallToolExpectToolError(
		"updateAuditLogRetention",
		map[string]any{
			"organization_id": orgID,
			"mode":            "DELETE_AFTER",
			"retention_days":  7,
		},
	)
	assert.Contains(t, msg, "retention_days")
}

func TestMCP_AuditLogRetention_RBAC(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID().String()

	admin := testutil.NewClientInOrg(t, testutil.RoleAdmin, owner)
	adminMC := testutil.NewMCPClient(t, admin)

	var got struct {
		AuditLogRetention mcpAuditLogRetention `json:"audit_log_retention"`
	}

	adminMC.CallToolInto("getAuditLogRetention", map[string]any{"organization_id": orgID}, &got)
	assert.Equal(t, "SERVER_DEFAULT", got.AuditLogRetention.Mode)

	msg := adminMC.CallToolExpectToolError(
		"updateAuditLogRetention",
		map[string]any{
			"organization_id": orgID,
			"mode":            "KEEP_ALL",
		},
	)
	assert.Contains(t, msg, "permission denied")

	viewer := testutil.NewClientInOrg(t, testutil.RoleViewer, owner)
	viewerMC := testutil.NewMCPClient(t, viewer)

	msg = viewerMC.CallToolExpectToolError("getAuditLogRetention", map[string]any{"organization_id": orgID})
	assert.Contains(t, msg, "permission denied")
}

func TestMCP_AuditLogRetention_TenantIsolation(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	other := testutil.NewClient(t, testutil.RoleOwner)
	otherMC := testutil.NewMCPClient(t, other)
	orgID := owner.GetOrganizationID().String()

	msg := otherMC.CallToolExpectToolError("getAuditLogRetention", map[string]any{"organization_id": orgID})
	assert.NotEmpty(t, msg)

	msg = otherMC.CallToolExpectToolError(
		"updateAuditLogRetention",
		map[string]any{
			"organization_id": orgID,
			"mode":            "DELETE_AFTER",
			"retention_days":  30,
		},
	)
	assert.NotEmpty(t, msg)
}
