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
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
)

const documentVersionChangesQuery = `
	query($id: ID!, $baseVersionId: ID) {
		node(id: $id) {
			... on DocumentVersion {
				id
				comparisonBase {
					id
					major
					minor
				}
				changes(baseVersionId: $baseVersionId) {
					baseVersion {
						id
						major
						minor
					}
					version {
						id
						major
						minor
					}
					propertyChanges {
						property
						oldValue
						newValue
					}
					blocks {
						change
						blockType
						headingLevel
						segments {
							change
							text
						}
					}
					changedBlockCount
				}
			}
		}
	}
`

type (
	comparedVersion struct {
		ID    string `json:"id"`
		Major int    `json:"major"`
		Minor int    `json:"minor"`
	}

	comparedSegment struct {
		Change string `json:"change"`
		Text   string `json:"text"`
	}

	comparedBlock struct {
		Change       string            `json:"change"`
		BlockType    string            `json:"blockType"`
		HeadingLevel *int              `json:"headingLevel"`
		Segments     []comparedSegment `json:"segments"`
	}

	comparedProperty struct {
		Property string `json:"property"`
		OldValue string `json:"oldValue"`
		NewValue string `json:"newValue"`
	}

	versionComparison struct {
		BaseVersion       comparedVersion    `json:"baseVersion"`
		Version           comparedVersion    `json:"version"`
		PropertyChanges   []comparedProperty `json:"propertyChanges"`
		Blocks            []comparedBlock    `json:"blocks"`
		ChangedBlockCount int                `json:"changedBlockCount"`
	}

	versionChangesResult struct {
		Node *struct {
			ID             string             `json:"id"`
			ComparisonBase *comparedVersion   `json:"comparisonBase"`
			Changes        *versionComparison `json:"changes"`
		} `json:"node"`
	}
)

func paragraphBlock(change string, segments ...comparedSegment) comparedBlock {
	return comparedBlock{Change: change, BlockType: "paragraph", Segments: segments}
}

// setDocumentParagraphs replaces the document content with one paragraph per
// line.
func setDocumentParagraphs(t *testing.T, owner *testutil.Client, docID string, paragraphs ...string) {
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
				"id":      docID,
				"content": factory.ProseMirrorPlainText(strings.Join(paragraphs, "\n")),
			},
		},
	)
	require.NoError(t, err)
}

func setDocumentClassification(t *testing.T, owner *testutil.Client, docID string, classification string) {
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
				"id":             docID,
				"classification": classification,
			},
		},
	)
	require.NoError(t, err)
}

func queryVersionChanges(t *testing.T, client *testutil.Client, versionID string, baseVersionID *string) versionChangesResult {
	t.Helper()

	variables := map[string]any{"id": versionID}
	if baseVersionID != nil {
		variables["baseVersionId"] = *baseVersionID
	}

	var result versionChangesResult

	err := client.Execute(documentVersionChangesQuery, variables, &result)
	require.NoError(t, err)
	require.NotNil(t, result.Node)

	return result
}

// publishedComparedVersions publishes a first version, then a second one that
// changes, inserts and deletes paragraphs and raises the classification.
func publishedComparedVersions(t *testing.T, owner *testutil.Client) (string, string) {
	t.Helper()

	docID := factory.NewDocument(owner).WithTitle(factory.SafeName("Access Control Policy")).Create()

	setDocumentParagraphs(
		t,
		owner,
		docID,
		"Scope",
		"Access is reviewed every quarter.",
		"Logs are kept for one year.",
		"Passwords rotate yearly.",
	)
	first := publishMajorDocumentVersion(t, owner, docID)

	setDocumentParagraphs(
		t,
		owner,
		docID,
		"Scope",
		"Access is reviewed every month.",
		"Backups are tested twice a year.",
		"Logs are kept for one year.",
	)
	setDocumentClassification(t, owner, docID, "CONFIDENTIAL")
	second := publishMajorDocumentVersion(t, owner, docID)

	return first, second
}

func TestDocumentVersion_Comparison(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	viewer := testutil.NewClientInOrg(t, testutil.RoleViewer, owner)
	employee := testutil.NewClientInOrg(t, testutil.RoleEmployee, owner)

	t.Run(
		"compares two published versions",
		func(t *testing.T) {
			t.Parallel()

			owner := owner.ForTest(t)
			first, second := publishedComparedVersions(t, owner)

			result := queryVersionChanges(t, owner, second, nil)
			require.NotNil(t, result.Node.ComparisonBase)
			require.NotNil(t, result.Node.Changes)

			changes := result.Node.Changes

			assert.Equal(t, first, result.Node.ComparisonBase.ID)
			assert.Equal(t, comparedVersion{ID: first, Major: 1}, changes.BaseVersion)
			assert.Equal(t, comparedVersion{ID: second, Major: 2}, changes.Version)
			assert.Equal(
				t,
				[]comparedProperty{
					{Property: "CLASSIFICATION", OldValue: "INTERNAL", NewValue: "CONFIDENTIAL"},
				},
				changes.PropertyChanges,
			)
			assert.Equal(
				t,
				[]comparedBlock{
					paragraphBlock("UNCHANGED", comparedSegment{Change: "EQUAL", Text: "Scope"}),
					paragraphBlock(
						"CHANGED",
						comparedSegment{Change: "EQUAL", Text: "Access is reviewed every "},
						comparedSegment{Change: "DELETED", Text: "quarter"},
						comparedSegment{Change: "INSERTED", Text: "month"},
						comparedSegment{Change: "EQUAL", Text: "."},
					),
					paragraphBlock("INSERTED", comparedSegment{Change: "INSERTED", Text: "Backups are tested twice a year."}),
					paragraphBlock("UNCHANGED", comparedSegment{Change: "EQUAL", Text: "Logs are kept for one year."}),
					paragraphBlock("DELETED", comparedSegment{Change: "DELETED", Text: "Passwords rotate yearly."}),
				},
				changes.Blocks,
			)
			assert.Equal(t, 3, changes.ChangedBlockCount)

			explicit := queryVersionChanges(t, owner, second, &first)
			require.NotNil(t, explicit.Node.Changes)
			assert.Equal(t, changes.Blocks, explicit.Node.Changes.Blocks)

			reverse := queryVersionChanges(t, owner, first, &second)
			require.NotNil(t, reverse.Node.Changes)
			assert.Equal(t, 3, reverse.Node.Changes.ChangedBlockCount)
			assert.Equal(
				t,
				[]comparedProperty{
					{Property: "CLASSIFICATION", OldValue: "CONFIDENTIAL", NewValue: "INTERNAL"},
				},
				reverse.Node.Changes.PropertyChanges,
			)

			original := queryVersionChanges(t, owner, first, nil)
			assert.Nil(t, original.Node.ComparisonBase)
			assert.Nil(t, original.Node.Changes)
		},
	)

	t.Run(
		"compares with the last approved version over a later direct publish",
		func(t *testing.T) {
			t.Parallel()

			owner := owner.ForTest(t)
			approverIDs := []string{owner.GetProfileID().String()}
			docID := factory.NewDocument(owner).WithTitle(factory.SafeName("Backup Policy")).Create()

			setDocumentParagraphs(t, owner, docID, "Scope", "Backups run every week.")
			requestDocumentApproval(t, owner, docID, approverIDs)
			approveLatestDocumentVersion(t, owner, docID)
			approved := latestDocumentVersionID(t, owner, docID)

			setDocumentParagraphs(t, owner, docID, "Scope", "Backups run every day.")
			direct := publishMajorDocumentVersion(t, owner, docID)

			setDocumentParagraphs(t, owner, docID, "Scope", "Backups run every hour.")
			requestDocumentApproval(t, owner, docID, approverIDs)
			pending := latestDocumentVersionID(t, owner, docID)

			result := queryVersionChanges(t, owner, pending, nil)
			require.NotNil(t, result.Node.ComparisonBase)
			require.NotNil(t, result.Node.Changes)

			assert.Equal(t, approved, result.Node.ComparisonBase.ID)
			assert.Equal(t, comparedVersion{ID: approved, Major: 1}, result.Node.Changes.BaseVersion)
			assert.Equal(
				t,
				[]comparedBlock{
					paragraphBlock("UNCHANGED", comparedSegment{Change: "EQUAL", Text: "Scope"}),
					paragraphBlock(
						"CHANGED",
						comparedSegment{Change: "EQUAL", Text: "Backups run every "},
						comparedSegment{Change: "DELETED", Text: "week"},
						comparedSegment{Change: "INSERTED", Text: "hour"},
						comparedSegment{Change: "EQUAL", Text: "."},
					),
				},
				result.Node.Changes.Blocks,
			)

			directResult := queryVersionChanges(t, owner, direct, nil)
			require.NotNil(t, directResult.Node.ComparisonBase)
			assert.Equal(t, approved, directResult.Node.ComparisonBase.ID)
		},
	)

	t.Run(
		"refuses a base version of another document",
		func(t *testing.T) {
			t.Parallel()

			owner := owner.ForTest(t)
			first := publishMajorDocumentVersion(t, owner, factory.NewDocument(owner).Create())
			other := publishMajorDocumentVersion(t, owner, factory.NewDocument(owner).Create())

			_, err := owner.Do(
				documentVersionChangesQuery,
				map[string]any{
					"id":            first,
					"baseVersionId": other,
				},
			)
			testutil.RequireErrorCode(t, err, "INVALID")
		},
	)

	t.Run(
		"viewer reads the changes",
		func(t *testing.T) {
			t.Parallel()

			first, second := publishedComparedVersions(t, owner.ForTest(t))

			result := queryVersionChanges(t, viewer.ForTest(t), second, nil)
			require.NotNil(t, result.Node.ComparisonBase)
			require.NotNil(t, result.Node.Changes)

			assert.Equal(t, first, result.Node.ComparisonBase.ID)
			assert.Equal(t, 3, result.Node.Changes.ChangedBlockCount)
		},
	)

	t.Run(
		"another organization cannot compare the versions",
		func(t *testing.T) {
			t.Parallel()

			first, second := publishedComparedVersions(t, owner.ForTest(t))
			outsider := testutil.NewClient(t, testutil.RoleOwner)

			var result versionChangesResult

			err := outsider.Execute(documentVersionChangesQuery, map[string]any{"id": second}, &result)
			testutil.AssertNodeNotAccessible(t, err, result.Node == nil, "DocumentVersion")

			own := publishMajorDocumentVersion(t, outsider, factory.NewDocument(outsider).Create())

			_, err = outsider.Do(
				documentVersionChangesQuery,
				map[string]any{
					"id":            own,
					"baseVersionId": first,
				},
			)
			testutil.RequireForbiddenError(t, err, "another organization's version cannot be a comparison base")
		},
	)

	t.Run(
		"approver reads the changes of a pending version",
		func(t *testing.T) {
			t.Parallel()

			owner := owner.ForTest(t)
			employee := employee.ForTest(t)
			docID := factory.NewDocument(owner).WithTitle(factory.SafeName("Incident Response Plan")).Create()

			setDocumentParagraphs(t, owner, docID, "Scope", "Incidents are reported within one day.")
			first := publishMajorDocumentVersion(t, owner, docID)

			setDocumentParagraphs(t, owner, docID, "Scope", "Incidents are reported within one hour.")
			requestDocumentApproval(t, owner, docID, []string{employee.GetProfileID().String()})
			pending := latestDocumentVersionID(t, owner, docID)

			const approvableQuery = `
				query($docId: ID!) {
					viewer {
						approvableDocument(id: $docId) {
							versions(first: 1, orderBy: { field: CREATED_AT, direction: DESC }) {
								edges {
									node {
										id
										changelog
										comparisonBase {
											id
											major
											minor
										}
										changes {
											changedBlockCount
											propertyChanges {
												property
											}
											blocks {
												change
												blockType
												headingLevel
												segments {
													change
													text
												}
											}
										}
									}
								}
							}
						}
					}
				}
			`

			var result struct {
				Viewer struct {
					ApprovableDocument *struct {
						Versions struct {
							Edges []struct {
								Node struct {
									ID             string           `json:"id"`
									Changelog      string           `json:"changelog"`
									ComparisonBase *comparedVersion `json:"comparisonBase"`
									Changes        *struct {
										ChangedBlockCount int                `json:"changedBlockCount"`
										PropertyChanges   []comparedProperty `json:"propertyChanges"`
										Blocks            []comparedBlock    `json:"blocks"`
									} `json:"changes"`
								} `json:"node"`
							} `json:"edges"`
						} `json:"versions"`
					} `json:"approvableDocument"`
				} `json:"viewer"`
			}

			err := employee.Execute(approvableQuery, map[string]any{"docId": docID}, &result)
			require.NoError(t, err)
			require.NotNil(t, result.Viewer.ApprovableDocument)
			require.Len(t, result.Viewer.ApprovableDocument.Versions.Edges, 1)

			version := result.Viewer.ApprovableDocument.Versions.Edges[0].Node
			require.NotNil(t, version.ComparisonBase)
			require.NotNil(t, version.Changes)

			assert.Equal(t, pending, version.ID)
			assert.Equal(t, "Test changelog", version.Changelog)
			assert.Equal(t, comparedVersion{ID: first, Major: 1}, *version.ComparisonBase)
			assert.Equal(t, 1, version.Changes.ChangedBlockCount)
			assert.Empty(t, version.Changes.PropertyChanges)
			assert.Equal(
				t,
				[]comparedBlock{
					paragraphBlock("UNCHANGED", comparedSegment{Change: "EQUAL", Text: "Scope"}),
					paragraphBlock(
						"CHANGED",
						comparedSegment{Change: "EQUAL", Text: "Incidents are reported within one "},
						comparedSegment{Change: "DELETED", Text: "day"},
						comparedSegment{Change: "INSERTED", Text: "hour"},
						comparedSegment{Change: "EQUAL", Text: "."},
					),
				},
				version.Changes.Blocks,
			)

			_, err = employee.Do(
				`
					query($docId: ID!) {
						viewer {
							approvableDocument(id: $docId) {
								versions(first: 1, orderBy: { field: CREATED_AT, direction: DESC }) {
									edges {
										node {
											changes {
												baseVersion { id }
											}
										}
									}
								}
							}
						}
					}
				`,
				map[string]any{"docId": docID},
			)
			testutil.RequireForbiddenError(t, err, "the approver cannot read the base version itself")

			_, err = employee.Do(
				`
					query($docId: ID!) {
						viewer {
							approvableDocument(id: $docId) {
								versions(first: 1, orderBy: { field: CREATED_AT, direction: DESC }) {
									edges {
										node {
											comparisonBase {
												changes { changedBlockCount }
											}
										}
									}
								}
							}
						}
					}
				`,
				map[string]any{"docId": docID},
			)
			testutil.RequireForbiddenError(t, err, "the approver cannot compare the base version")

			var nodeResult versionChangesResult

			err = employee.Execute(documentVersionChangesQuery, map[string]any{"id": pending}, &nodeResult)
			testutil.AssertNodeNotAccessible(t, err, nodeResult.Node == nil, "DocumentVersion")
		},
	)
}
