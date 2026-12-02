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
	"go.probo.inc/probo/pkg/coredata"
)

const auditLogRetentionQuery = `
	query($id: ID!) {
		node(id: $id) {
			... on Organization {
				auditLogRetention {
					mode
					retentionDays
					effectiveRetentionDays
					serverDefaultRetentionDays
					maxRetentionDays
					minRetentionDays
					maxSelectableRetentionDays
					cutoff
					expiredEntryCount
					lastPurge {
						entryId
						ranAt
						cutoff
						deletedCount
					}
					updatedAt
					updatedBy {
						id
					}
				}
			}
		}
	}
`

const auditLogRetentionPreviewQuery = `
	query($id: ID!, $mode: AuditLogRetentionMode!, $retentionDays: Int) {
		node(id: $id) {
			... on Organization {
				auditLogRetentionPreview(mode: $mode, retentionDays: $retentionDays) {
					effectiveRetentionDays
					cutoff
					entryCount
				}
			}
		}
	}
`

const updateAuditLogRetentionMutation = `
	mutation($input: UpdateAuditLogRetentionInput!) {
		updateAuditLogRetention(input: $input) {
			organization {
				id
			}
			auditLogRetention {
				mode
				retentionDays
				effectiveRetentionDays
				serverDefaultRetentionDays
				maxRetentionDays
				minRetentionDays
				maxSelectableRetentionDays
				cutoff
				expiredEntryCount
				updatedAt
				updatedBy {
					id
				}
			}
		}
	}
`

const auditLogRetentionDay = 24 * time.Hour

type (
	auditLogRetentionResult struct {
		Mode                       string     `json:"mode"`
		RetentionDays              *int       `json:"retentionDays"`
		EffectiveRetentionDays     *int       `json:"effectiveRetentionDays"`
		ServerDefaultRetentionDays *int       `json:"serverDefaultRetentionDays"`
		MaxRetentionDays           *int       `json:"maxRetentionDays"`
		MinRetentionDays           int        `json:"minRetentionDays"`
		MaxSelectableRetentionDays int        `json:"maxSelectableRetentionDays"`
		Cutoff                     *time.Time `json:"cutoff"`
		ExpiredEntryCount          int        `json:"expiredEntryCount"`
		LastPurge                  *struct {
			EntryID      string    `json:"entryId"`
			RanAt        time.Time `json:"ranAt"`
			Cutoff       time.Time `json:"cutoff"`
			DeletedCount int       `json:"deletedCount"`
		} `json:"lastPurge"`
		UpdatedAt *time.Time `json:"updatedAt"`
		UpdatedBy *struct {
			ID string `json:"id"`
		} `json:"updatedBy"`
	}

	auditLogRetentionPreviewResult struct {
		EffectiveRetentionDays *int       `json:"effectiveRetentionDays"`
		Cutoff                 *time.Time `json:"cutoff"`
		EntryCount             int        `json:"entryCount"`
	}
)

func getAuditLogRetention(client *testutil.Client) (auditLogRetentionResult, error) {
	var result struct {
		Node *struct {
			AuditLogRetention auditLogRetentionResult `json:"auditLogRetention"`
		} `json:"node"`
	}

	err := client.ExecuteConnect(
		auditLogRetentionQuery,
		map[string]any{"id": client.GetOrganizationID().String()},
		&result,
	)
	if err != nil || result.Node == nil {
		return auditLogRetentionResult{}, err
	}

	return result.Node.AuditLogRetention, nil
}

func previewAuditLogRetention(
	client *testutil.Client,
	mode string,
	retentionDays *int,
) (auditLogRetentionPreviewResult, error) {
	var result struct {
		Node *struct {
			AuditLogRetentionPreview auditLogRetentionPreviewResult `json:"auditLogRetentionPreview"`
		} `json:"node"`
	}

	err := client.ExecuteConnect(
		auditLogRetentionPreviewQuery,
		map[string]any{
			"id":            client.GetOrganizationID().String(),
			"mode":          mode,
			"retentionDays": retentionDays,
		},
		&result,
	)
	if err != nil || result.Node == nil {
		return auditLogRetentionPreviewResult{}, err
	}

	return result.Node.AuditLogRetentionPreview, nil
}

func updateAuditLogRetention(
	client *testutil.Client,
	organizationID string,
	mode string,
	retentionDays *int,
) (auditLogRetentionResult, error) {
	var result struct {
		UpdateAuditLogRetention struct {
			AuditLogRetention auditLogRetentionResult `json:"auditLogRetention"`
		} `json:"updateAuditLogRetention"`
	}

	err := client.ExecuteConnect(
		updateAuditLogRetentionMutation,
		map[string]any{
			"input": map[string]any{
				"organizationId": organizationID,
				"mode":           mode,
				"retentionDays":  retentionDays,
			},
		},
		&result,
	)

	return result.UpdateAuditLogRetention.AuditLogRetention, err
}

// requireRetentionCutoff checks that a cutoff sits on a UTC midnight
// window days back, the alignment of a daily run.
func requireRetentionCutoff(t *testing.T, cutoff *time.Time, window int) {
	t.Helper()

	require.NotNil(t, cutoff)
	assert.True(t, cutoff.Equal(cutoff.UTC().Truncate(auditLogRetentionDay)), "cutoff %s is not at midnight UTC", cutoff)

	expected := time.Now().UTC().Truncate(auditLogRetentionDay).Add(-time.Duration(window) * auditLogRetentionDay)
	assert.WithinDuration(t, expected, *cutoff, auditLogRetentionDay)
}

func TestAuditLogRetention_FollowsServerByDefault(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)

	retention, err := getAuditLogRetention(owner)
	require.NoError(t, err)

	assert.Equal(t, "SERVER_DEFAULT", retention.Mode)
	assert.Nil(t, retention.RetentionDays)
	assert.Equal(t, new(90), retention.EffectiveRetentionDays)
	assert.Equal(t, new(90), retention.ServerDefaultRetentionDays)
	assert.Nil(t, retention.MaxRetentionDays)
	assert.Equal(t, 30, retention.MinRetentionDays)
	assert.Equal(t, 3650, retention.MaxSelectableRetentionDays)
	requireRetentionCutoff(t, retention.Cutoff, 90)
	assert.Equal(t, 0, retention.ExpiredEntryCount)
	assert.Nil(t, retention.LastPurge)
	assert.Nil(t, retention.UpdatedAt)
	assert.Nil(t, retention.UpdatedBy)
}

func TestAuditLogRetention_OwnerChoosesRetention(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID().String()

	retention, err := updateAuditLogRetention(owner, orgID, "DELETE_AFTER", new(1825))
	require.NoError(t, err)

	assert.Equal(t, "DELETE_AFTER", retention.Mode)
	assert.Equal(t, new(1825), retention.RetentionDays)
	assert.Equal(t, new(1825), retention.EffectiveRetentionDays)
	requireRetentionCutoff(t, retention.Cutoff, 1825)
	require.NotNil(t, retention.UpdatedAt)
	require.NotNil(t, retention.UpdatedBy)
	assert.Equal(t, owner.GetProfileID().String(), retention.UpdatedBy.ID)

	stored, err := getAuditLogRetention(owner)
	require.NoError(t, err)
	assert.Equal(t, "DELETE_AFTER", stored.Mode)
	assert.Equal(t, new(1825), stored.RetentionDays)

	retention, err = updateAuditLogRetention(owner, orgID, "KEEP_ALL", nil)
	require.NoError(t, err)

	assert.Equal(t, "KEEP_ALL", retention.Mode)
	assert.Nil(t, retention.RetentionDays)
	assert.Nil(t, retention.EffectiveRetentionDays)
	assert.Nil(t, retention.Cutoff)
	assert.Equal(t, 0, retention.ExpiredEntryCount)

	retention, err = updateAuditLogRetention(owner, orgID, "SERVER_DEFAULT", nil)
	require.NoError(t, err)

	assert.Equal(t, "SERVER_DEFAULT", retention.Mode)
	assert.Nil(t, retention.RetentionDays)
	assert.Equal(t, new(90), retention.EffectiveRetentionDays)
	requireRetentionCutoff(t, retention.Cutoff, 90)
	assert.NotNil(t, retention.UpdatedAt)
}

func TestAuditLogRetention_RefusesInvalidChoices(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID().String()

	tests := []struct {
		name string
		mode string
		days *int
	}{
		{name: "period without days", mode: "DELETE_AFTER"},
		{name: "period too short", mode: "DELETE_AFTER", days: new(29)},
		{name: "period too long", mode: "DELETE_AFTER", days: new(3651)},
		{name: "keep all with days", mode: "KEEP_ALL", days: new(365)},
		{name: "server setting with days", mode: "SERVER_DEFAULT", days: new(365)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := updateAuditLogRetention(owner, orgID, tt.mode, tt.days)
			testutil.RequireErrorCode(t, err, "INVALID")

			_, err = previewAuditLogRetention(owner, tt.mode, tt.days)
			testutil.RequireErrorCode(t, err, "INVALID")
		})
	}
}

func TestAuditLogRetention_PreviewCountsEntriesToDelete(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID()
	now := time.Now()

	for _, age := range []time.Duration{400, 100, 10} {
		factory.SeedAuditLogEntry(
			t,
			orgID,
			"iam:organization:get",
			coredata.AuditLogActorTypeUser,
			"{}",
			now.Add(-age*auditLogRetentionDay),
		)
	}

	retention, err := getAuditLogRetention(owner)
	require.NoError(t, err)
	assert.Equal(t, 2, retention.ExpiredEntryCount, "the server setting deletes the entries older than 90 days")

	tests := []struct {
		name      string
		mode      string
		days      *int
		wantCount int
		wantDays  *int
	}{
		{name: "one year", mode: "DELETE_AFTER", days: new(365), wantCount: 1, wantDays: new(365)},
		{name: "thirty days", mode: "DELETE_AFTER", days: new(30), wantCount: 2, wantDays: new(30)},
		{name: "server setting", mode: "SERVER_DEFAULT", wantCount: 2, wantDays: new(90)},
		{name: "keep all", mode: "KEEP_ALL"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			preview, err := previewAuditLogRetention(owner, tt.mode, tt.days)
			require.NoError(t, err)

			assert.Equal(t, tt.wantCount, preview.EntryCount)
			assert.Equal(t, tt.wantDays, preview.EffectiveRetentionDays)

			if tt.wantDays == nil {
				assert.Nil(t, preview.Cutoff)

				return
			}

			requireRetentionCutoff(t, preview.Cutoff, *tt.wantDays)
		})
	}
}

func TestAuditLogRetention_ShowsLastPurge(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID()
	now := time.Now().UTC().Truncate(time.Second)

	factory.SeedAuditLogEntry(
		t,
		orgID,
		"iam:audit-log:purge",
		coredata.AuditLogActorTypeSystem,
		`{"mode":"SERVER_DEFAULT","retentionDays":90,"cutoff":"2026-08-01T00:00:00Z","deletedCount":7}`,
		now.Add(-2*auditLogRetentionDay),
	)
	latest := factory.SeedAuditLogEntry(
		t,
		orgID,
		"iam:audit-log:purge",
		coredata.AuditLogActorTypeSystem,
		`{"mode":"SERVER_DEFAULT","retentionDays":90,"cutoff":"2026-08-03T00:00:00Z","deletedCount":42}`,
		now.Add(-time.Hour),
	)

	retention, err := getAuditLogRetention(owner)
	require.NoError(t, err)
	require.NotNil(t, retention.LastPurge)

	assert.Equal(t, latest, retention.LastPurge.EntryID)
	assert.True(t, retention.LastPurge.RanAt.Equal(now.Add(-time.Hour)))
	assert.True(t, retention.LastPurge.Cutoff.Equal(time.Date(2026, time.August, 3, 0, 0, 0, 0, time.UTC)))
	assert.Equal(t, 42, retention.LastPurge.DeletedCount)
}

func TestAuditLogRetention_ChangeIsAuditLogged(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID().String()

	_, err := updateAuditLogRetention(owner, orgID, "DELETE_AFTER", new(730))
	require.NoError(t, err)

	const query = `
		query($id: ID!) {
			node(id: $id) {
				... on Organization {
					auditLogEntries(first: 10, filter: { action: "iam:audit-log-retention:update" }) {
						edges {
							node {
								actorId
								actorType
								outcome
								resourceId
							}
						}
					}
				}
			}
		}
	`

	var result struct {
		Node struct {
			AuditLogEntries struct {
				Edges []struct {
					Node struct {
						ActorID    string `json:"actorId"`
						ActorType  string `json:"actorType"`
						Outcome    string `json:"outcome"`
						ResourceID string `json:"resourceId"`
					} `json:"node"`
				} `json:"edges"`
			} `json:"auditLogEntries"`
		} `json:"node"`
	}

	err = owner.ExecuteConnect(query, map[string]any{"id": orgID}, &result)
	require.NoError(t, err)
	require.Len(t, result.Node.AuditLogEntries.Edges, 1)

	entry := result.Node.AuditLogEntries.Edges[0].Node
	assert.Equal(t, owner.GetUserID().String(), entry.ActorID)
	assert.Equal(t, "USER", entry.ActorType)
	assert.Equal(t, "ALLOWED", entry.Outcome)
	assert.Equal(t, orgID, entry.ResourceID)
}

func TestAuditLogRetention_Permissions(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID().String()

	t.Run("admin reads and previews but cannot change", func(t *testing.T) {
		t.Parallel()

		admin := testutil.NewClientInOrg(t, testutil.RoleAdmin, owner)

		retention, err := getAuditLogRetention(admin)
		require.NoError(t, err)
		assert.Equal(t, "SERVER_DEFAULT", retention.Mode)

		_, err = previewAuditLogRetention(admin, "DELETE_AFTER", new(365))
		require.NoError(t, err)

		_, err = updateAuditLogRetention(admin, orgID, "DELETE_AFTER", new(30))
		testutil.RequireForbiddenError(t, err)
	})

	for _, role := range []testutil.TestRole{testutil.RoleViewer, testutil.RoleEmployee} {
		t.Run(string(role)+" cannot read or change", func(t *testing.T) {
			t.Parallel()

			member := testutil.NewClientInOrg(t, role, owner)

			_, err := getAuditLogRetention(member)
			testutil.RequireForbiddenError(t, err)

			_, err = previewAuditLogRetention(member, "KEEP_ALL", nil)
			testutil.RequireForbiddenError(t, err)

			_, err = updateAuditLogRetention(member, orgID, "KEEP_ALL", nil)
			testutil.RequireForbiddenError(t, err)
		})
	}
}

func TestAuditLogRetention_OtherOrganizationCannotChange(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	other := testutil.NewClient(t, testutil.RoleOwner)

	_, err := updateAuditLogRetention(other, owner.GetOrganizationID().String(), "DELETE_AFTER", new(30))
	testutil.RequireForbiddenError(t, err)

	var result struct {
		Node *struct {
			AuditLogRetention *auditLogRetentionResult `json:"auditLogRetention"`
		} `json:"node"`
	}

	err = other.ExecuteConnect(
		auditLogRetentionQuery,
		map[string]any{"id": owner.GetOrganizationID().String()},
		&result,
	)
	require.Error(t, err)

	retention, err := getAuditLogRetention(owner)
	require.NoError(t, err)
	assert.Equal(t, "SERVER_DEFAULT", retention.Mode)
}
