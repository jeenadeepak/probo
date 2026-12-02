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
	"encoding/json"
	"fmt"
	"maps"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/journey"
	"go.probo.inc/probo/e2e/internal/testutil"
)

const (
	approvalRulesSettingsQuery = `
		query($id: ID!) {
			node(id: $id) {
				... on Organization {
					documentApprovalSettings {
						blockSelfApproval
						requireApproval
						minimumApprovers
						updatedAt
					}
				}
			}
		}
	`

	approvalRulesUpdateMutation = `
		mutation($input: UpdateDocumentApprovalSettingsInput!) {
			updateDocumentApprovalSettings(input: $input) {
				documentApprovalSettings {
					blockSelfApproval
					requireApproval
					minimumApprovers
					updatedAt
				}
			}
		}
	`

	approvalRulesUpdateOrganizationMutation = `
		mutation($input: UpdateDocumentApprovalSettingsInput!) {
			updateDocumentApprovalSettings(input: $input) {
				organization {
					id
					documentApprovalSettings {
						blockSelfApproval
						requireApproval
						minimumApprovers
						updatedAt
					}
				}
			}
		}
	`

	approvalRulesPublishMutation = `
		mutation($input: PublishDocumentInput!) {
			publishDocument(input: $input) {
				documentVersion {
					id
					status
					publishedBy { id }
				}
				approvalQuorum {
					id
					requestedBy { id }
				}
			}
		}
	`

	approvalRulesBulkPublishMutation = `
		mutation($input: BulkPublishDocumentsInput!) {
			bulkPublishDocuments(input: $input) {
				documentVersions { id status }
			}
		}
	`

	approvalRulesApproveMutation = `
		mutation($input: ApproveDocumentVersionInput!) {
			approveDocumentVersion(input: $input) {
				approvalDecision { id state }
			}
		}
	`

	approvalRulesRejectMutation = `
		mutation($input: RejectDocumentVersionInput!) {
			rejectDocumentVersion(input: $input) {
				approvalDecision { id state }
			}
		}
	`

	approvalRulesVersionQuery = `
		query($id: ID!) {
			node(id: $id) {
				... on DocumentVersion {
					id
					status
					publishedBy { id }
				}
			}
		}
	`

	approvalRulesDocumentVersionsQuery = `
		query($id: ID!) {
			node(id: $id) {
				... on Document {
					versions(first: 10) {
						edges { node { id } }
					}
				}
			}
		}
	`

	approvalRulesPublishRiskListMutation = `
		mutation($input: PublishRiskListInput!) {
			publishRiskList(input: $input) {
				documentVersionEdge { node { id status } }
			}
		}
	`
)

type (
	approvalRulesSettings struct {
		BlockSelfApproval bool    `json:"blockSelfApproval"`
		RequireApproval   bool    `json:"requireApproval"`
		MinimumApprovers  int     `json:"minimumApprovers"`
		UpdatedAt         *string `json:"updatedAt"`
	}

	approvalRulesProfile struct {
		ID string `json:"id"`
	}

	approvalRulesVersion struct {
		ID          string                `json:"id"`
		Status      string                `json:"status"`
		PublishedBy *approvalRulesProfile `json:"publishedBy"`
	}

	approvalRulesPublishResult struct {
		DocumentVersion approvalRulesVersion `json:"documentVersion"`
		ApprovalQuorum  *struct {
			ID          string                `json:"id"`
			RequestedBy *approvalRulesProfile `json:"requestedBy"`
		} `json:"approvalQuorum"`
	}
)

func approvalRulesGetSettings(
	client *testutil.Client,
	organizationID string,
) (*approvalRulesSettings, error) {
	var result struct {
		Node *struct {
			DocumentApprovalSettings approvalRulesSettings `json:"documentApprovalSettings"`
		} `json:"node"`
	}

	err := client.Execute(
		approvalRulesSettingsQuery,
		map[string]any{"id": organizationID},
		&result,
	)
	if err != nil {
		return nil, err
	}

	if result.Node == nil {
		return nil, nil
	}

	return &result.Node.DocumentApprovalSettings, nil
}

func approvalRulesUpdateSettings(
	client *testutil.Client,
	organizationID string,
	settings map[string]any,
) (*approvalRulesSettings, error) {
	input := map[string]any{"organizationId": organizationID}
	maps.Copy(input, settings)

	var result struct {
		UpdateDocumentApprovalSettings struct {
			DocumentApprovalSettings approvalRulesSettings `json:"documentApprovalSettings"`
		} `json:"updateDocumentApprovalSettings"`
	}

	err := client.Execute(
		approvalRulesUpdateMutation,
		map[string]any{"input": input},
		&result,
	)
	if err != nil {
		return nil, err
	}

	return &result.UpdateDocumentApprovalSettings.DocumentApprovalSettings, nil
}

func approvalRulesMustUpdateSettings(
	t *testing.T,
	owner *testutil.Client,
	settings map[string]any,
) *approvalRulesSettings {
	t.Helper()

	updated, err := approvalRulesUpdateSettings(
		owner,
		owner.GetOrganizationID().String(),
		settings,
	)
	require.NoError(t, err)

	return updated
}

func approvalRulesPublish(
	client *testutil.Client,
	documentID string,
	minor bool,
	approverIDs []string,
) (*approvalRulesPublishResult, error) {
	input := map[string]any{
		"documentId": documentID,
		"minor":      minor,
		"changelog":  "Approval rules test",
	}
	if approverIDs != nil {
		input["approverIds"] = approverIDs
	}

	var result struct {
		PublishDocument approvalRulesPublishResult `json:"publishDocument"`
	}

	err := client.Execute(
		approvalRulesPublishMutation,
		map[string]any{"input": input},
		&result,
	)
	if err != nil {
		return nil, err
	}

	return &result.PublishDocument, nil
}

func approvalRulesBulkPublish(
	client *testutil.Client,
	documentIDs []string,
	minor bool,
) error {
	return client.Execute(
		approvalRulesBulkPublishMutation,
		map[string]any{
			"input": map[string]any{
				"documentIds": documentIDs,
				"minor":       minor,
				"changelog":   "Approval rules bulk test",
			},
		},
		nil,
	)
}

func approvalRulesApprove(client *testutil.Client, versionID string) error {
	return client.Execute(
		approvalRulesApproveMutation,
		map[string]any{
			"input": map[string]any{"documentVersionId": versionID},
		},
		nil,
	)
}

func approvalRulesReject(client *testutil.Client, versionID string) error {
	return client.Execute(
		approvalRulesRejectMutation,
		map[string]any{
			"input": map[string]any{"documentVersionId": versionID},
		},
		nil,
	)
}

func approvalRulesGetVersion(
	t *testing.T,
	client *testutil.Client,
	versionID string,
) approvalRulesVersion {
	t.Helper()

	var result struct {
		Node approvalRulesVersion `json:"node"`
	}

	err := client.Execute(
		approvalRulesVersionQuery,
		map[string]any{"id": versionID},
		&result,
	)
	require.NoError(t, err)

	return result.Node
}

func approvalRulesVersionCount(
	t *testing.T,
	client *testutil.Client,
	documentID string,
) int {
	t.Helper()

	var result struct {
		Node struct {
			Versions struct {
				Edges []struct {
					Node struct {
						ID string `json:"id"`
					} `json:"node"`
				} `json:"edges"`
			} `json:"versions"`
		} `json:"node"`
	}

	err := client.Execute(
		approvalRulesDocumentVersionsQuery,
		map[string]any{"id": documentID},
		&result,
	)
	require.NoError(t, err)

	return len(result.Node.Versions.Edges)
}

func approvalRulesPublishRiskList(
	client *testutil.Client,
	minor bool,
	approverIDs []string,
) error {
	return client.Execute(
		approvalRulesPublishRiskListMutation,
		map[string]any{
			"input": map[string]any{
				"organizationId": client.GetOrganizationID().String(),
				"approverIds":    approverIDs,
				"minor":          minor,
			},
		},
		nil,
	)
}

func approvalRulesRequireInvalid(t *testing.T, err error, message string) {
	t.Helper()

	testutil.RequireErrorCode(t, err, "INVALID")
	assert.Contains(t, err.Error(), message)
}

func TestDocumentApprovalRules_Defaults(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)

	t.Run(
		"settings default to every rule off",
		func(t *testing.T) {
			t.Parallel()

			settings, err := approvalRulesGetSettings(
				owner.ForTest(t),
				owner.GetOrganizationID().String(),
			)
			require.NoError(t, err)
			require.NotNil(t, settings)

			assert.False(t, settings.BlockSelfApproval)
			assert.False(t, settings.RequireApproval)
			assert.Equal(t, 1, settings.MinimumApprovers)
			assert.Nil(t, settings.UpdatedAt)
		},
	)

	t.Run(
		"minor publish works",
		func(t *testing.T) {
			t.Parallel()

			client := owner.ForTest(t)
			documentID := factory.NewDocument(client).Create()

			result, err := approvalRulesPublish(client, documentID, true, nil)
			require.NoError(t, err)

			assert.Equal(t, "PUBLISHED", result.DocumentVersion.Status)
			require.NotNil(t, result.DocumentVersion.PublishedBy)
			assert.Equal(t, client.GetProfileID().String(), result.DocumentVersion.PublishedBy.ID)
		},
	)

	t.Run(
		"major publish without approvers works",
		func(t *testing.T) {
			t.Parallel()

			client := owner.ForTest(t)
			documentID := factory.NewDocument(client).Create()

			result, err := approvalRulesPublish(client, documentID, false, []string{})
			require.NoError(t, err)

			assert.Equal(t, "PUBLISHED", result.DocumentVersion.Status)
			assert.Nil(t, result.ApprovalQuorum)
			require.NotNil(t, result.DocumentVersion.PublishedBy)
			assert.Equal(t, client.GetProfileID().String(), result.DocumentVersion.PublishedBy.ID)
		},
	)

	t.Run(
		"requester can list themselves as an approver",
		func(t *testing.T) {
			t.Parallel()

			client := owner.ForTest(t)
			documentID := factory.NewDocument(client).Create()

			result, err := approvalRulesPublish(
				client,
				documentID,
				false,
				[]string{client.GetProfileID().String()},
			)
			require.NoError(t, err)

			assert.Equal(t, "PENDING_APPROVAL", result.DocumentVersion.Status)
			require.NotNil(t, result.ApprovalQuorum)
			require.NotNil(t, result.ApprovalQuorum.RequestedBy)
			assert.Equal(t, client.GetProfileID().String(), result.ApprovalQuorum.RequestedBy.ID)
		},
	)
}

func TestDocumentApprovalRules_UpdateSettings(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	organizationID := owner.GetOrganizationID().String()

	updated := approvalRulesMustUpdateSettings(
		t,
		owner,
		map[string]any{"requireApproval": true},
	)
	assert.True(t, updated.RequireApproval)
	assert.False(t, updated.BlockSelfApproval)
	assert.Equal(t, 1, updated.MinimumApprovers)
	assert.NotNil(t, updated.UpdatedAt)

	updated = approvalRulesMustUpdateSettings(
		t,
		owner,
		map[string]any{"minimumApprovers": 3},
	)
	assert.True(t, updated.RequireApproval, "an omitted setting keeps its value")
	assert.False(t, updated.BlockSelfApproval)
	assert.Equal(t, 3, updated.MinimumApprovers)

	settings, err := approvalRulesGetSettings(owner, organizationID)
	require.NoError(t, err)
	require.NotNil(t, settings)
	assert.Equal(t, *updated, *settings)

	tests := []struct {
		name             string
		minimumApprovers int
	}{
		{name: "minimum approvers below 1", minimumApprovers: 0},
		{name: "minimum approvers above 100", minimumApprovers: 101},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				_, err := approvalRulesUpdateSettings(
					owner.ForTest(t),
					organizationID,
					map[string]any{"minimumApprovers": tt.minimumApprovers},
				)
				approvalRulesRequireInvalid(t, err, "minimum_approvers")
			},
		)
	}
}

func TestDocumentApprovalRules_UpdateReturnsOrganization(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	organizationID := owner.GetOrganizationID().String()

	var result struct {
		UpdateDocumentApprovalSettings struct {
			Organization struct {
				ID                       string                `json:"id"`
				DocumentApprovalSettings approvalRulesSettings `json:"documentApprovalSettings"`
			} `json:"organization"`
		} `json:"updateDocumentApprovalSettings"`
	}

	err := owner.Execute(
		approvalRulesUpdateOrganizationMutation,
		map[string]any{
			"input": map[string]any{
				"organizationId":    organizationID,
				"blockSelfApproval": true,
				"minimumApprovers":  2,
			},
		},
		&result,
	)
	require.NoError(t, err)

	organization := result.UpdateDocumentApprovalSettings.Organization
	assert.Equal(t, organizationID, organization.ID)
	assert.True(t, organization.DocumentApprovalSettings.BlockSelfApproval)
	assert.False(t, organization.DocumentApprovalSettings.RequireApproval)
	assert.Equal(t, 2, organization.DocumentApprovalSettings.MinimumApprovers)
	assert.NotNil(t, organization.DocumentApprovalSettings.UpdatedAt)
}

func TestDocumentApprovalRules_CLI(t *testing.T) {
	t.Parallel()

	session := newPRBSession(t)

	var settings approvalRulesSettings

	viewed := session.must(
		"document",
		"approval-settings",
		"view",
		"--org",
		session.orgID,
		"--json",
	)
	require.NoError(t, json.Unmarshal([]byte(viewed), &settings), "stdout:\n%s", viewed)
	assert.False(t, settings.BlockSelfApproval)
	assert.False(t, settings.RequireApproval)
	assert.Equal(t, 1, settings.MinimumApprovers)
	assert.Nil(t, settings.UpdatedAt)

	_, stderr, err := session.run(
		"document",
		"approval-settings",
		"update",
		"--org",
		session.orgID,
	)
	require.Error(t, err)
	assert.Contains(t, stderr, "at least one field must be specified")

	updated := session.must(
		"document",
		"approval-settings",
		"update",
		"--org",
		session.orgID,
		"--block-self-approval",
		"--minimum-approvers",
		"2",
		"--json",
	)

	settings = approvalRulesSettings{}
	require.NoError(t, json.Unmarshal([]byte(updated), &settings), "stdout:\n%s", updated)
	assert.True(t, settings.BlockSelfApproval)
	assert.False(t, settings.RequireApproval, "an omitted flag keeps its value")
	assert.Equal(t, 2, settings.MinimumApprovers)
	assert.NotNil(t, settings.UpdatedAt)

	viewed = session.must(
		"document",
		"approval-settings",
		"view",
		"--org",
		session.orgID,
		"--json",
	)

	settings = approvalRulesSettings{}
	require.NoError(t, json.Unmarshal([]byte(viewed), &settings), "stdout:\n%s", viewed)
	assert.True(t, settings.BlockSelfApproval)
	assert.Equal(t, 2, settings.MinimumApprovers)
}

func TestDocumentApprovalRules_RequireApproval(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	approverID := factory.CreateUser(owner, factory.Attrs{"fullName": "Jane Doe"})
	factory.CreateRisk(owner, factory.Attrs{"name": "Acme Cloud outage"})

	approvalRulesMustUpdateSettings(
		t,
		owner,
		map[string]any{"requireApproval": true},
	)

	t.Run(
		"minor publish is refused",
		func(t *testing.T) {
			t.Parallel()

			client := owner.ForTest(t)
			documentID := factory.NewDocument(client).Create()

			_, err := approvalRulesPublish(client, documentID, true, nil)
			approvalRulesRequireInvalid(t, err, "approval is required")
			assert.Equal(t, 0, approvalRulesVersionCount(t, client, documentID))
		},
	)

	t.Run(
		"major publish without approvers is refused",
		func(t *testing.T) {
			t.Parallel()

			client := owner.ForTest(t)
			documentID := factory.NewDocument(client).Create()

			_, err := approvalRulesPublish(client, documentID, false, []string{})
			approvalRulesRequireInvalid(t, err, "approval is required")
			assert.Equal(t, 0, approvalRulesVersionCount(t, client, documentID))
		},
	)

	t.Run(
		"bulk publish of a document without default approvers is refused",
		func(t *testing.T) {
			t.Parallel()

			client := owner.ForTest(t)
			documentID := factory.NewDocument(client).Create()

			err := approvalRulesBulkPublish(client, []string{documentID}, false)
			approvalRulesRequireInvalid(t, err, "approval is required")
			assert.Equal(t, 0, approvalRulesVersionCount(t, client, documentID))
		},
	)

	t.Run(
		"bulk minor publish is refused",
		func(t *testing.T) {
			t.Parallel()

			client := owner.ForTest(t)
			documentID := createTestDocumentWithApprovers(t, client, []string{approverID})

			err := approvalRulesBulkPublish(client, []string{documentID}, true)
			approvalRulesRequireInvalid(t, err, "approval is required")
			assert.Equal(t, 0, approvalRulesVersionCount(t, client, documentID))
		},
	)

	t.Run(
		"bulk publish of a document with default approvers requests approval",
		func(t *testing.T) {
			t.Parallel()

			client := owner.ForTest(t)
			documentID := createTestDocumentWithApprovers(t, client, []string{approverID})

			err := approvalRulesBulkPublish(client, []string{documentID}, false)
			require.NoError(t, err)

			version := approvalRulesGetVersion(t, client, latestDocumentVersionID(t, client, documentID))
			assert.Equal(t, "PENDING_APPROVAL", version.Status)
		},
	)

	t.Run(
		"approval request is accepted",
		func(t *testing.T) {
			t.Parallel()

			client := owner.ForTest(t)
			documentID := factory.NewDocument(client).Create()

			result, err := approvalRulesPublish(client, documentID, false, []string{approverID})
			require.NoError(t, err)

			assert.Equal(t, "PENDING_APPROVAL", result.DocumentVersion.Status)
			assert.Nil(t, result.DocumentVersion.PublishedBy)
			require.NotNil(t, result.ApprovalQuorum)
			require.NotNil(t, result.ApprovalQuorum.RequestedBy)
			assert.Equal(t, client.GetProfileID().String(), result.ApprovalQuorum.RequestedBy.ID)
		},
	)

	t.Run(
		"generated document published without approvers is refused",
		func(t *testing.T) {
			t.Parallel()

			err := approvalRulesPublishRiskList(owner.ForTest(t), false, []string{})
			approvalRulesRequireInvalid(t, err, "approval is required")
		},
	)
}

func TestDocumentApprovalRules_MinimumApprovers(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	firstApproverID := factory.CreateUser(owner, factory.Attrs{"fullName": "Jane Doe"})
	secondApproverID := factory.CreateUser(owner, factory.Attrs{"fullName": "John Doe"})
	factory.CreateRisk(owner, factory.Attrs{"name": "Acme Cloud outage"})

	approvalRulesMustUpdateSettings(
		t,
		owner,
		map[string]any{"minimumApprovers": 2},
	)

	t.Run(
		"request listing fewer approvers is refused",
		func(t *testing.T) {
			t.Parallel()

			client := owner.ForTest(t)
			documentID := factory.NewDocument(client).Create()

			_, err := approvalRulesPublish(client, documentID, false, []string{firstApproverID})
			approvalRulesRequireInvalid(t, err, "at least 2 approvers are required")
			assert.Equal(t, 0, approvalRulesVersionCount(t, client, documentID))
		},
	)

	t.Run(
		"request listing enough approvers is accepted",
		func(t *testing.T) {
			t.Parallel()

			client := owner.ForTest(t)
			documentID := factory.NewDocument(client).Create()

			result, err := approvalRulesPublish(
				client,
				documentID,
				false,
				[]string{firstApproverID, secondApproverID},
			)
			require.NoError(t, err)
			assert.Equal(t, "PENDING_APPROVAL", result.DocumentVersion.Status)
		},
	)

	t.Run(
		"publish without approvers is not an approval request",
		func(t *testing.T) {
			t.Parallel()

			client := owner.ForTest(t)
			documentID := factory.NewDocument(client).Create()

			result, err := approvalRulesPublish(client, documentID, false, []string{})
			require.NoError(t, err)
			assert.Equal(t, "PUBLISHED", result.DocumentVersion.Status)
		},
	)

	t.Run(
		"generated document request listing fewer approvers is refused",
		func(t *testing.T) {
			t.Parallel()

			err := approvalRulesPublishRiskList(owner.ForTest(t), false, []string{firstApproverID})
			approvalRulesRequireInvalid(t, err, "at least 2 approvers are required")
		},
	)
}

func TestDocumentApprovalRules_SelfApprovalJourney(t *testing.T) {
	t.Parallel()

	world := journey.New(t)
	alice := world.NewActor("Alice", testutil.RoleOwner)
	bob := world.NewMemberActor("Bob", testutil.RoleAdmin, alice)

	aliceProfileID := alice.Client().GetProfileID().String()
	bobProfileID := bob.Client().GetProfileID().String()

	var (
		sharedDocumentID string
		sharedVersionID  string
		bobDocumentID    string
		bobVersionID     string
	)

	alice.Step(
		"requests approval of a policy from herself and Bob",
		func() error {
			sharedDocumentID = factory.NewDocument(alice.Client()).WithTitle("Access control policy").Create()

			result, err := approvalRulesPublish(
				alice.Client(),
				sharedDocumentID,
				false,
				[]string{aliceProfileID, bobProfileID},
			)
			if err != nil {
				return fmt.Errorf("cannot request approval: %w", err)
			}

			sharedVersionID = result.DocumentVersion.ID

			assert.Equal(t, "PENDING_APPROVAL", result.DocumentVersion.Status)
			require.NotNil(t, result.ApprovalQuorum)
			require.NotNil(t, result.ApprovalQuorum.RequestedBy)
			assert.Equal(t, aliceProfileID, result.ApprovalQuorum.RequestedBy.ID)

			return nil
		},
	)

	alice.Step(
		"blocks self-approval",
		func() error {
			settings, err := approvalRulesUpdateSettings(
				alice.Client(),
				alice.Client().GetOrganizationID().String(),
				map[string]any{"blockSelfApproval": true},
			)
			if err != nil {
				return fmt.Errorf("cannot update document approval settings: %w", err)
			}

			assert.True(t, settings.BlockSelfApproval)

			return nil
		},
	)

	alice.Step(
		"cannot approve the policy she sent for approval",
		func() error {
			err := approvalRulesApprove(alice.Client(), sharedVersionID)
			approvalRulesRequireInvalid(t, err, "self-approval is not allowed")

			return nil
		},
	)

	bob.Step(
		"approves the policy",
		func() error {
			if err := approvalRulesApprove(bob.Client(), sharedVersionID); err != nil {
				return fmt.Errorf("cannot approve: %w", err)
			}

			version := approvalRulesGetVersion(t, bob.Client(), sharedVersionID)
			assert.Equal(t, "PENDING_APPROVAL", version.Status, "Alice's decision is still pending")

			return nil
		},
	)

	alice.Step(
		"can still reject the policy she sent for approval",
		func() error {
			if err := approvalRulesReject(alice.Client(), sharedVersionID); err != nil {
				return fmt.Errorf("cannot reject: %w", err)
			}

			version := approvalRulesGetVersion(t, alice.Client(), sharedVersionID)
			assert.Equal(t, "REJECTED", version.Status)

			return nil
		},
	)

	alice.Step(
		"cannot list herself as an approver",
		func() error {
			documentID := factory.NewDocument(alice.Client()).WithTitle("Incident response policy").Create()

			_, err := approvalRulesPublish(
				alice.Client(),
				documentID,
				false,
				[]string{bobProfileID, aliceProfileID},
			)
			approvalRulesRequireInvalid(t, err, "self-approval is not allowed")

			return nil
		},
	)

	alice.Step(
		"requests approval of a policy from Bob",
		func() error {
			bobDocumentID = factory.NewDocument(alice.Client()).WithTitle("Vendor management policy").Create()

			result, err := approvalRulesPublish(
				alice.Client(),
				bobDocumentID,
				false,
				[]string{bobProfileID},
			)
			if err != nil {
				return fmt.Errorf("cannot request approval: %w", err)
			}

			bobVersionID = result.DocumentVersion.ID

			require.NotNil(t, result.ApprovalQuorum)
			require.NotNil(t, result.ApprovalQuorum.RequestedBy)
			assert.Equal(t, aliceProfileID, result.ApprovalQuorum.RequestedBy.ID)

			return nil
		},
	)

	bob.Step(
		"approves the policy, which publishes it",
		func() error {
			if err := approvalRulesApprove(bob.Client(), bobVersionID); err != nil {
				return fmt.Errorf("cannot approve: %w", err)
			}

			version := approvalRulesGetVersion(t, bob.Client(), bobVersionID)
			assert.Equal(t, "PUBLISHED", version.Status)
			require.NotNil(t, version.PublishedBy, "the requester is recorded as the publisher")
			assert.Equal(t, aliceProfileID, version.PublishedBy.ID)

			return nil
		},
	)

	bob.Step(
		"publishes a minor version of the policy",
		func() error {
			updateDocumentContent(t, bob.Client(), bobDocumentID, "Vendors are reviewed every year.")

			result, err := approvalRulesPublish(bob.Client(), bobDocumentID, true, nil)
			if err != nil {
				return fmt.Errorf("cannot publish minor version: %w", err)
			}

			assert.Equal(t, "PUBLISHED", result.DocumentVersion.Status)
			require.NotNil(t, result.DocumentVersion.PublishedBy)
			assert.Equal(t, bobProfileID, result.DocumentVersion.PublishedBy.ID)

			return nil
		},
	)
}

func TestDocumentApprovalRules_RBAC(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	admin := testutil.NewClientInOrg(t, testutil.RoleAdmin, owner)
	viewer := testutil.NewClientInOrg(t, testutil.RoleViewer, owner)
	auditor := testutil.NewClientInOrg(t, testutil.RoleAuditor, owner)
	otherOwner := testutil.NewClient(t, testutil.RoleOwner)

	organizationID := owner.GetOrganizationID().String()

	approvalRulesMustUpdateSettings(
		t,
		owner,
		map[string]any{"minimumApprovers": 2},
	)

	readers := []struct {
		name   string
		client *testutil.Client
	}{
		{name: "owner", client: owner},
		{name: "admin", client: admin},
		{name: "viewer", client: viewer},
		{name: "auditor", client: auditor},
	}

	for _, reader := range readers {
		t.Run(
			reader.name+" reads the settings",
			func(t *testing.T) {
				t.Parallel()

				settings, err := approvalRulesGetSettings(reader.client.ForTest(t), organizationID)
				require.NoError(t, err)
				require.NotNil(t, settings)
				assert.Equal(t, 2, settings.MinimumApprovers)
			},
		)
	}

	t.Run(
		"owner updates the settings",
		func(t *testing.T) {
			t.Parallel()

			settings, err := approvalRulesUpdateSettings(
				owner.ForTest(t),
				organizationID,
				map[string]any{"minimumApprovers": 2},
			)
			require.NoError(t, err)
			assert.Equal(t, 2, settings.MinimumApprovers)
		},
	)

	denied := []struct {
		name   string
		client *testutil.Client
	}{
		{name: "admin", client: admin},
		{name: "viewer", client: viewer},
		{name: "auditor", client: auditor},
	}

	for _, member := range denied {
		t.Run(
			member.name+" cannot update the settings",
			func(t *testing.T) {
				t.Parallel()

				_, err := approvalRulesUpdateSettings(
					member.client.ForTest(t),
					organizationID,
					map[string]any{"requireApproval": true},
				)
				testutil.RequireForbiddenError(t, err)
			},
		)
	}

	t.Run(
		"member of another organization cannot read the settings",
		func(t *testing.T) {
			t.Parallel()

			settings, err := approvalRulesGetSettings(otherOwner.ForTest(t), organizationID)
			testutil.AssertNodeNotAccessible(t, err, settings == nil, "Organization")
		},
	)

	t.Run(
		"member of another organization cannot update the settings",
		func(t *testing.T) {
			t.Parallel()

			_, err := approvalRulesUpdateSettings(
				otherOwner.ForTest(t),
				organizationID,
				map[string]any{"requireApproval": true},
			)
			require.Error(t, err)
		},
	)
}
