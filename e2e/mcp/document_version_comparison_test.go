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
	mcpComparedSegment struct {
		Change string `json:"change"`
		Text   string `json:"text"`
	}

	mcpComparedBlock struct {
		Change    string               `json:"change"`
		BlockType string               `json:"block_type"`
		Segments  []mcpComparedSegment `json:"segments"`
	}

	mcpComparedVersion struct {
		ID        string `json:"id"`
		Major     int    `json:"major"`
		Minor     int    `json:"minor"`
		Changelog string `json:"changelog"`
	}

	mcpCompareResult struct {
		Comparison *struct {
			BaseVersion     mcpComparedVersion `json:"base_version"`
			Version         mcpComparedVersion `json:"version"`
			PropertyChanges []struct {
				Property string `json:"property"`
				OldValue string `json:"old_value"`
				NewValue string `json:"new_value"`
			} `json:"property_changes"`
			Blocks            []mcpComparedBlock `json:"blocks"`
			ChangedBlockCount int                `json:"changed_block_count"`
		} `json:"comparison"`
	}
)

// mcpPublishDocumentContent sets the document content and classification,
// then publishes it as a new major version, and returns the version ID.
func mcpPublishDocumentContent(t *testing.T, owner *testutil.Client, documentID string, classification string, text string) string {
	t.Helper()

	_, err := owner.Do(
		`
			mutation($input: UpdateDocumentInput!) {
				updateDocument(input: $input) {
					document { id }
				}
			}
		`,
		map[string]any{
			"input": map[string]any{
				"id":             documentID,
				"classification": classification,
				"content":        factory.ProseMirrorPlainText(text),
			},
		},
	)
	require.NoError(t, err)

	var result struct {
		PublishDocument struct {
			DocumentVersion struct {
				ID string `json:"id"`
			} `json:"documentVersion"`
		} `json:"publishDocument"`
	}

	err = owner.Execute(
		`
			mutation($input: PublishDocumentInput!) {
				publishDocument(input: $input) {
					documentVersion { id }
				}
			}
		`,
		map[string]any{
			"input": map[string]any{
				"documentId":  documentID,
				"minor":       false,
				"approverIds": []string{},
				"changelog":   "Quarterly review",
			},
		},
		&result,
	)
	require.NoError(t, err)

	return result.PublishDocument.DocumentVersion.ID
}

func TestMCP_Document_CompareVersions(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	mc := testutil.NewMCPClient(t, owner)

	documentID := factory.NewDocument(owner).WithTitle(factory.SafeName("Access Control Policy")).Create()
	first := mcpPublishDocumentContent(t, owner, documentID, "INTERNAL", "Scope\nAccess is reviewed every quarter.")
	second := mcpPublishDocumentContent(t, owner, documentID, "SECRET", "Scope\nAccess is reviewed every month.")

	var result mcpCompareResult
	mc.CallToolInto(
		"compareDocumentVersions",
		map[string]any{"version_id": second},
		&result,
	)
	require.NotNil(t, result.Comparison)

	assert.Equal(t, first, result.Comparison.BaseVersion.ID)
	assert.Equal(t, 1, result.Comparison.BaseVersion.Major)
	assert.Equal(t, second, result.Comparison.Version.ID)
	assert.Equal(t, "Quarterly review", result.Comparison.Version.Changelog)
	assert.Equal(t, 1, result.Comparison.ChangedBlockCount)
	require.Len(t, result.Comparison.PropertyChanges, 1)
	assert.Equal(t, "CLASSIFICATION", result.Comparison.PropertyChanges[0].Property)
	assert.Equal(t, "INTERNAL", result.Comparison.PropertyChanges[0].OldValue)
	assert.Equal(t, "SECRET", result.Comparison.PropertyChanges[0].NewValue)
	assert.Equal(
		t,
		[]mcpComparedBlock{
			{
				Change:    "UNCHANGED",
				BlockType: "paragraph",
				Segments:  []mcpComparedSegment{{Change: "EQUAL", Text: "Scope"}},
			},
			{
				Change:    "CHANGED",
				BlockType: "paragraph",
				Segments: []mcpComparedSegment{
					{Change: "EQUAL", Text: "Access is reviewed every "},
					{Change: "DELETED", Text: "quarter"},
					{Change: "INSERTED", Text: "month"},
					{Change: "EQUAL", Text: "."},
				},
			},
		},
		result.Comparison.Blocks,
	)

	var explicit mcpCompareResult
	mc.CallToolInto(
		"compareDocumentVersions",
		map[string]any{
			"version_id":      first,
			"base_version_id": second,
		},
		&explicit,
	)
	require.NotNil(t, explicit.Comparison)
	assert.Equal(t, second, explicit.Comparison.BaseVersion.ID)
	assert.Equal(t, 1, explicit.Comparison.ChangedBlockCount)

	var original mcpCompareResult
	mc.CallToolInto(
		"compareDocumentVersions",
		map[string]any{"version_id": first},
		&original,
	)
	assert.Nil(t, original.Comparison)

	otherDocumentID := factory.NewDocument(owner).Create()
	other := mcpPublishDocumentContent(t, owner, otherDocumentID, "INTERNAL", "Scope")

	errText := mc.CallToolExpectToolError(
		"compareDocumentVersions",
		map[string]any{
			"version_id":      second,
			"base_version_id": other,
		},
	)
	assert.Contains(t, errText, "base_version_id")
}
