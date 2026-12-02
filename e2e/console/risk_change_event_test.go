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

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
)

func TestRisk_ChangeHistory(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	otherOwner := testutil.NewClient(t, testutil.RoleOwner)

	riskID := factory.CreateRisk(owner, factory.Attrs{"name": "Backup restore fails", "category": "Operations"})

	events := listRiskChangeEvents(t, owner, riskID)
	require.Len(t, events, 1)
	assert.Equal(t, "CREATED", events[0].ChangeType)
	assert.Nil(t, events[0].Before)
	require.NotNil(t, events[0].After)
	assert.JSONEq(t, `{"name":"Backup restore fails","category":"Operations"}`, *events[0].After)
	require.NotNil(t, events[0].Actor)

	const updateQuery = `
		mutation($input: UpdateRiskInput!) {
			updateRisk(input: $input) { risk { id } }
		}
	`

	for range 2 {
		err := owner.Execute(updateQuery, map[string]any{
			"input": map[string]any{"id": riskID, "note": "Reviewed in Q4"},
		}, nil)
		require.NoError(t, err)
	}

	events = listRiskChangeEvents(t, owner, riskID)
	require.Len(t, events, 2, "the second update changes nothing and records no event")
	assert.Equal(t, "UPDATED", events[0].ChangeType)
	assert.JSONEq(t, `{"note":""}`, *events[0].Before)
	assert.JSONEq(t, `{"note":"Reviewed in Q4"}`, *events[0].After)

	controlID := factory.CreateInternalControl(owner)

	const linkQuery = `
		mutation($input: CreateRiskInternalControlMappingInput!) {
			createRiskInternalControlMapping(input: $input) { riskEdge { node { id } } }
		}
	`

	err := owner.Execute(linkQuery, map[string]any{
		"input": map[string]any{"riskId": riskID, "internalControlId": controlID},
	}, nil)
	require.NoError(t, err)

	const unlinkQuery = `
		mutation($input: DeleteRiskInternalControlMappingInput!) {
			deleteRiskInternalControlMapping(input: $input) { deletedInternalControlId }
		}
	`

	err = owner.Execute(unlinkQuery, map[string]any{
		"input": map[string]any{"riskId": riskID, "internalControlId": controlID},
	}, nil)
	require.NoError(t, err)

	events = listRiskChangeEvents(t, owner, riskID)
	require.Len(t, events, 4)
	assert.JSONEq(t, `{"internal_control_ids":["`+controlID+`"]}`, *events[0].Before)
	assert.JSONEq(t, `{"internal_control_ids":[]}`, *events[0].After)
	assert.JSONEq(t, `{"internal_control_ids":[]}`, *events[1].Before)
	assert.JSONEq(t, `{"internal_control_ids":["`+controlID+`"]}`, *events[1].After)

	const nodeQuery = `
		query($id: ID!) {
			node(id: $id) {
				__typename
				... on RiskChangeEvent { id changeType }
			}
		}
	`

	var other struct {
		Node *struct {
			ID string `json:"id"`
		} `json:"node"`
	}

	err = otherOwner.Execute(nodeQuery, map[string]any{"id": events[0].ID}, &other)
	testutil.AssertNodeNotAccessible(t, err, other.Node == nil, "risk change event")

	err = owner.Execute(`
		mutation($input: DeleteRiskInput!) {
			deleteRisk(input: $input) { deletedRiskId }
		}
	`, map[string]any{"input": map[string]any{"riskId": riskID}}, nil)
	require.NoError(t, err)

	var node struct {
		Node *struct {
			Typename   string `json:"__typename"`
			ChangeType string `json:"changeType"`
		} `json:"node"`
	}

	err = owner.Execute(nodeQuery, map[string]any{"id": events[3].ID}, &node)
	require.NoError(t, err, "the events of a deleted risk stay readable")
	require.NotNil(t, node.Node)
	assert.Equal(t, "RiskChangeEvent", node.Node.Typename)
	assert.Equal(t, "CREATED", node.Node.ChangeType)
}

type riskChangeEventNode struct {
	ID         string  `json:"id"`
	ChangeType string  `json:"changeType"`
	Before     *string `json:"before"`
	After      *string `json:"after"`
	Actor      *struct {
		ID string `json:"id"`
	} `json:"actor"`
}

func listRiskChangeEvents(t *testing.T, owner *testutil.Client, riskID string) []riskChangeEventNode {
	t.Helper()

	const query = `
		query($id: ID!) {
			node(id: $id) {
				... on Risk {
					changeEvents(first: 20) {
						edges { node { id changeType before after actor { id } } }
					}
				}
			}
		}
	`

	var result struct {
		Node struct {
			ChangeEvents struct {
				Edges []struct {
					Node riskChangeEventNode `json:"node"`
				} `json:"edges"`
			} `json:"changeEvents"`
		} `json:"node"`
	}

	err := owner.Execute(query, map[string]any{"id": riskID}, &result)
	require.NoError(t, err)

	events := make([]riskChangeEventNode, len(result.Node.ChangeEvents.Edges))
	for i, edge := range result.Node.ChangeEvents.Edges {
		events[i] = edge.Node
	}

	return events
}
