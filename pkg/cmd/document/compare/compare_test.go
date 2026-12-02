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

package compare

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vektah/gqlparser/v2"
	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/validator/rules"
)

// ansiStyle matches the styling a terminal output may add to titles.
var ansiStyle = regexp.MustCompile("\x1b\\[[0-9;]*m")

func unchangedBlock(text string) comparisonBlock {
	return comparisonBlock{
		Change:    "UNCHANGED",
		BlockType: "paragraph",
		Segments:  []textSegment{{Change: "EQUAL", Text: text}},
	}
}

func TestCompareQuery_MatchesConsoleSchema(t *testing.T) {
	t.Parallel()

	matches, err := filepath.Glob("../../../server/api/console/v1/graphql/*.graphql")
	require.NoError(t, err)
	require.NotEmpty(t, matches)

	sources := make([]*ast.Source, 0, len(matches))
	for _, match := range matches {
		input, err := os.ReadFile(match)
		require.NoError(t, err)

		sources = append(
			sources,
			&ast.Source{
				Name:  filepath.Base(match),
				Input: string(input),
			},
		)
	}

	schema, err := gqlparser.LoadSchema(sources...)
	require.NoError(t, err)

	_, errs := gqlparser.LoadQueryWithRules(schema, compareQuery, rules.NewDefaultRules())
	require.Empty(t, errs)
}

func TestCompareResponse_Decodes(t *testing.T) {
	t.Parallel()

	const payload = `{
		"node": {
			"__typename": "DocumentVersion",
			"id": "version-2",
			"title": "Access Control Policy",
			"major": 2,
			"minor": 0,
			"changes": {
				"baseVersion": {"id": "version-1", "title": "Access Control Policy", "major": 1, "minor": 0, "changelog": ""},
				"version": {"id": "version-2", "title": "Access Control Policy", "major": 2, "minor": 0, "changelog": "Monthly reviews"},
				"propertyChanges": [{"property": "CLASSIFICATION", "oldValue": "INTERNAL", "newValue": "CONFIDENTIAL"}],
				"blocks": [
					{"change": "CHANGED", "blockType": "heading", "headingLevel": 2, "segments": [{"change": "EQUAL", "text": "Scope"}]}
				],
				"changedBlockCount": 1
			}
		}
	}`

	var resp compareResponse
	require.NoError(t, json.Unmarshal([]byte(payload), &resp))
	require.NotNil(t, resp.Node)
	require.NotNil(t, resp.Node.Changes)
	require.Len(t, resp.Node.Changes.Blocks, 1)
	require.NotNil(t, resp.Node.Changes.Blocks[0].HeadingLevel)

	assert.Equal(t, 2, *resp.Node.Changes.Blocks[0].HeadingLevel)
	assert.Equal(t, "CONFIDENTIAL", resp.Node.Changes.PropertyChanges[0].NewValue)
	assert.Equal(t, "Monthly reviews", resp.Node.Changes.Version.Changelog)
}

func TestWriteComparison(t *testing.T) {
	t.Parallel()

	level := 2
	c := &comparison{
		BaseVersion: comparedVersion{ID: "version-1", Title: "Access Control Policy", Major: 1},
		Version: comparedVersion{
			ID:        "version-2",
			Title:     "Access Control Policy",
			Major:     2,
			Changelog: "Access is reviewed every month.\nLogs are kept longer.",
		},
		PropertyChanges: []propertyChange{
			{Property: "CLASSIFICATION", OldValue: "INTERNAL", NewValue: "CONFIDENTIAL"},
		},
		Blocks: []comparisonBlock{
			{
				Change:       "UNCHANGED",
				BlockType:    "heading",
				HeadingLevel: &level,
				Segments:     []textSegment{{Change: "EQUAL", Text: "Scope"}},
			},
			unchangedBlock("Applies to Example Org."),
			unchangedBlock("Applies to every employee."),
			unchangedBlock("Applies to every contractor."),
			{
				Change:    "CHANGED",
				BlockType: "paragraph",
				Segments: []textSegment{
					{Change: "EQUAL", Text: "Access is reviewed every "},
					{Change: "DELETED", Text: "quarter"},
					{Change: "INSERTED", Text: "month"},
					{Change: "EQUAL", Text: "."},
				},
			},
			{
				Change:    "INSERTED",
				BlockType: "listItem",
				Segments:  []textSegment{{Change: "INSERTED", Text: "Backups are tested"}},
			},
			{
				Change:    "DELETED",
				BlockType: "codeBlock",
				Segments:  []textSegment{{Change: "DELETED", Text: "make audit\nmake report"}},
			},
			unchangedBlock("Logs are kept."),
			unchangedBlock("Questions go to the security team."),
		},
		ChangedBlockCount: 3,
	}

	var out bytes.Buffer

	writeComparison(&out, c)

	assert.Equal(
		t,
		"Access Control Policy\n"+
			"Version 2.0 compared with version 1.0: 3 changed blocks\n"+
			"\n"+
			"Changelog:\n"+
			"  Access is reviewed every month.\n"+
			"  Logs are kept longer.\n"+
			"\n"+
			"Properties:\n"+
			"  Classification: INTERNAL -> CONFIDENTIAL\n"+
			"\n"+
			"Content:\n"+
			"  ... 3 unchanged blocks\n"+
			"  Applies to every contractor.\n"+
			"~ Access is reviewed every [-quarter-][+month+].\n"+
			"+ * Backups are tested\n"+
			"- make audit\n"+
			"- make report\n"+
			"  Logs are kept.\n"+
			"  ... 1 unchanged block\n",
		ansiStyle.ReplaceAllString(out.String(), ""),
	)
}
