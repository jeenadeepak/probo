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

package richtext_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/richtext"
)

func pmDoc(blocks ...map[string]any) string {
	content := make([]any, len(blocks))
	for i, block := range blocks {
		content[i] = block
	}

	encoded, err := json.Marshal(
		map[string]any{
			"type":    "doc",
			"content": content,
		},
	)
	if err != nil {
		panic(err)
	}

	return string(encoded)
}

func pmText(text string) map[string]any {
	return map[string]any{"type": "text", "text": text}
}

func pmParagraph(inline ...map[string]any) map[string]any {
	paragraph := map[string]any{"type": "paragraph"}
	if len(inline) > 0 {
		paragraph["content"] = inline
	}

	return paragraph
}

func pmLine(text string) map[string]any {
	if text == "" {
		return pmParagraph()
	}

	return pmParagraph(pmText(text))
}

func pmHeading(level int, text string) map[string]any {
	return map[string]any{
		"type":    "heading",
		"attrs":   map[string]any{"level": level},
		"content": []map[string]any{pmText(text)},
	}
}

func pmBulletList(items ...string) map[string]any {
	content := make([]map[string]any, len(items))
	for i, item := range items {
		content[i] = map[string]any{
			"type":    "listItem",
			"content": []map[string]any{pmLine(item)},
		}
	}

	return map[string]any{"type": "bulletList", "content": content}
}

func pmTable(header []string, rows ...[]string) map[string]any {
	row := func(cellType string, cells []string) map[string]any {
		content := make([]map[string]any, len(cells))
		for i, cell := range cells {
			content[i] = map[string]any{
				"type":    cellType,
				"content": []map[string]any{pmLine(cell)},
			}
		}

		return map[string]any{"type": "tableRow", "content": content}
	}

	content := []map[string]any{row("tableHeader", header)}
	for _, cells := range rows {
		content = append(content, row("tableCell", cells))
	}

	return map[string]any{"type": "table", "content": content}
}

func pmCodeBlock(text string) map[string]any {
	return map[string]any{
		"type":    "codeBlock",
		"content": []map[string]any{pmText(text)},
	}
}

func pmBlockquote(text string) map[string]any {
	return map[string]any{
		"type":    "blockquote",
		"content": []map[string]any{pmLine(text)},
	}
}

func pmImage(fileID string, alt string) map[string]any {
	attrs := map[string]any{"fileId": fileID, "src": ""}
	if alt != "" {
		attrs["alt"] = alt
	}

	return map[string]any{"type": "image", "attrs": attrs}
}

func pmFile(fileID string, fileName string) map[string]any {
	return map[string]any{
		"type": "file",
		"attrs": map[string]any{
			"fileId":   fileID,
			"fileName": fileName,
			"mimeType": "application/pdf",
			"size":     2048,
		},
	}
}

func pmRule() map[string]any {
	return map[string]any{"type": "horizontalRule"}
}

func eq(text string) richtext.TextSegment {
	return richtext.TextSegment{Change: richtext.TextChangeEqual, Text: text}
}

func ins(text string) richtext.TextSegment {
	return richtext.TextSegment{Change: richtext.TextChangeInserted, Text: text}
}

func del(text string) richtext.TextSegment {
	return richtext.TextSegment{Change: richtext.TextChangeDeleted, Text: text}
}

func compared(change richtext.BlockChange, blockType string, segments ...richtext.TextSegment) richtext.ComparedBlock {
	if segments == nil {
		segments = []richtext.TextSegment{}
	}

	return richtext.ComparedBlock{Change: change, Type: blockType, Segments: segments}
}

func unchanged(blockType string, text string) richtext.ComparedBlock {
	return compared(richtext.BlockChangeUnchanged, blockType, eq(text))
}

func inserted(blockType string, text string) richtext.ComparedBlock {
	return compared(richtext.BlockChangeInserted, blockType, ins(text))
}

func deleted(blockType string, text string) richtext.ComparedBlock {
	return compared(richtext.BlockChangeDeleted, blockType, del(text))
}

func changed(blockType string, segments ...richtext.TextSegment) richtext.ComparedBlock {
	return compared(richtext.BlockChangeChanged, blockType, segments...)
}

func heading(change richtext.BlockChange, level int, segments ...richtext.TextSegment) richtext.ComparedBlock {
	block := compared(change, "heading", segments...)
	block.HeadingLevel = level

	return block
}

func TestCompareContent(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		base        string
		target      string
		wantBlocks  []richtext.ComparedBlock
		wantChanged int
	}{
		{
			name:   "identical documents",
			base:   pmDoc(pmLine("Scope"), pmLine("Access is reviewed every quarter.")),
			target: pmDoc(pmLine("Scope"), pmLine("Access is reviewed every quarter.")),
			wantBlocks: []richtext.ComparedBlock{
				unchanged("paragraph", "Scope"),
				unchanged("paragraph", "Access is reviewed every quarter."),
			},
		},
		{
			name:   "inserted paragraph",
			base:   pmDoc(pmLine("Scope"), pmLine("Logs are kept for one year.")),
			target: pmDoc(pmLine("Scope"), pmLine("Backups are tested twice a year."), pmLine("Logs are kept for one year.")),
			wantBlocks: []richtext.ComparedBlock{
				unchanged("paragraph", "Scope"),
				inserted("paragraph", "Backups are tested twice a year."),
				unchanged("paragraph", "Logs are kept for one year."),
			},
			wantChanged: 1,
		},
		{
			name:   "deleted paragraph",
			base:   pmDoc(pmLine("Scope"), pmLine("Backups are tested twice a year."), pmLine("Logs are kept for one year.")),
			target: pmDoc(pmLine("Scope"), pmLine("Logs are kept for one year.")),
			wantBlocks: []richtext.ComparedBlock{
				unchanged("paragraph", "Scope"),
				deleted("paragraph", "Backups are tested twice a year."),
				unchanged("paragraph", "Logs are kept for one year."),
			},
			wantChanged: 1,
		},
		{
			name:   "changed word",
			base:   pmDoc(pmLine("Access is reviewed every quarter.")),
			target: pmDoc(pmLine("Access is reviewed every month.")),
			wantBlocks: []richtext.ComparedBlock{
				changed("paragraph", eq("Access is reviewed every "), del("quarter"), ins("month"), eq(".")),
			},
			wantChanged: 1,
		},
		{
			name:   "rewritten words read as one change",
			base:   pmDoc(pmLine("Logs are kept for one year.")),
			target: pmDoc(pmLine("Logs are kept for two full years.")),
			wantBlocks: []richtext.ComparedBlock{
				changed("paragraph", eq("Logs are kept for "), del("one year"), ins("two full years"), eq(".")),
			},
			wantChanged: 1,
		},
		{
			name:   "dissimilar replacement is a deletion and an insertion",
			base:   pmDoc(pmLine("Scope"), pmLine("Passwords rotate yearly.")),
			target: pmDoc(pmLine("Scope"), pmLine("Vendors sign a contract.")),
			wantBlocks: []richtext.ComparedBlock{
				unchanged("paragraph", "Scope"),
				deleted("paragraph", "Passwords rotate yearly."),
				inserted("paragraph", "Vendors sign a contract."),
			},
			wantChanged: 2,
		},
		{
			name: "changed blocks pair with their closest match",
			base: pmDoc(
				pmLine("Access is reviewed every quarter."),
				pmLine("Logs are kept for one year."),
			),
			target: pmDoc(
				pmLine("Access is reviewed every month."),
				pmLine("Backups are tested twice a year."),
				pmLine("Logs are kept for two years."),
			),
			wantBlocks: []richtext.ComparedBlock{
				changed("paragraph", eq("Access is reviewed every "), del("quarter"), ins("month"), eq(".")),
				inserted("paragraph", "Backups are tested twice a year."),
				changed("paragraph", eq("Logs are kept for "), del("one year"), ins("two years"), eq(".")),
			},
			wantChanged: 3,
		},
		{
			name:   "heading level change",
			base:   pmDoc(pmHeading(1, "Scope"), pmLine("Applies to Example Org.")),
			target: pmDoc(pmHeading(2, "Scope"), pmLine("Applies to Example Org.")),
			wantBlocks: []richtext.ComparedBlock{
				heading(richtext.BlockChangeChanged, 2, eq("Scope")),
				unchanged("paragraph", "Applies to Example Org."),
			},
			wantChanged: 1,
		},
		{
			name:   "paragraph turned into a heading",
			base:   pmDoc(pmLine("Scope")),
			target: pmDoc(pmHeading(3, "Scope")),
			wantBlocks: []richtext.ComparedBlock{
				heading(richtext.BlockChangeChanged, 3, eq("Scope")),
			},
			wantChanged: 1,
		},
		{
			name: "list items, table cells, code and quotes keep their type",
			base: pmDoc(
				pmHeading(2, "Assets"),
				pmBulletList("Laptops", "Phones"),
				pmTable([]string{"Asset", "Owner"}, []string{"Laptop", "IT"}),
				pmCodeBlock("make audit"),
				pmBlockquote("Keep it simple."),
			),
			target: pmDoc(
				pmHeading(2, "Assets"),
				pmBulletList("Laptops", "Work Phones"),
				pmTable([]string{"Asset", "Owner"}, []string{"Laptop", "Security"}),
				pmCodeBlock("make audit report"),
				pmBlockquote("Keep it simple."),
			),
			wantBlocks: []richtext.ComparedBlock{
				heading(richtext.BlockChangeUnchanged, 2, eq("Assets")),
				unchanged("listItem", "Laptops"),
				changed("listItem", ins("Work "), eq("Phones")),
				unchanged("tableHeader", "Asset"),
				unchanged("tableHeader", "Owner"),
				unchanged("tableCell", "Laptop"),
				deleted("tableCell", "IT"),
				inserted("tableCell", "Security"),
				changed("codeBlock", eq("make audit"), ins(" report")),
				unchanged("blockquote", "Keep it simple."),
			},
			wantChanged: 4,
		},
		{
			name: "hard breaks and mentions are part of the text",
			base: pmDoc(
				pmParagraph(
					pmText("Owner:"),
					map[string]any{"type": "hardBreak"},
					map[string]any{
						"type":  "mention",
						"attrs": map[string]any{"id": "profile-1", "label": "Jane Doe"},
					},
				),
			),
			target: pmDoc(
				pmParagraph(
					pmText("Owner:"),
					map[string]any{"type": "hardBreak"},
					map[string]any{
						"type":  "mention",
						"attrs": map[string]any{"id": "profile-2", "label": "John Smith"},
					},
				),
			),
			wantBlocks: []richtext.ComparedBlock{
				changed("paragraph", eq("Owner:\n@"), del("Jane Doe"), ins("John Smith")),
			},
			wantChanged: 1,
		},
		{
			name:   "empty paragraphs are left out",
			base:   pmDoc(pmLine(""), pmLine("Scope"), pmLine("   ")),
			target: pmDoc(pmLine("Scope"), pmLine("")),
			wantBlocks: []richtext.ComparedBlock{
				unchanged("paragraph", "Scope"),
			},
		},
		{
			name:   "replaced image with the same caption",
			base:   pmDoc(pmImage("file-1", "Network diagram")),
			target: pmDoc(pmImage("file-2", "Network diagram")),
			wantBlocks: []richtext.ComparedBlock{
				changed("image", eq("Network diagram")),
			},
			wantChanged: 1,
		},
		{
			name:   "replaced image without caption",
			base:   pmDoc(pmImage("file-1", "")),
			target: pmDoc(pmImage("file-2", "")),
			wantBlocks: []richtext.ComparedBlock{
				compared(richtext.BlockChangeDeleted, "image"),
				compared(richtext.BlockChangeInserted, "image"),
			},
			wantChanged: 2,
		},
		{
			name:   "renamed file",
			base:   pmDoc(pmFile("file-1", "policy-v1.pdf")),
			target: pmDoc(pmFile("file-1", "policy-v2.pdf")),
			wantBlocks: []richtext.ComparedBlock{
				changed("file", eq("policy-"), del("v1"), ins("v2"), eq(".pdf")),
			},
			wantChanged: 1,
		},
		{
			name:   "removed horizontal rule",
			base:   pmDoc(pmLine("Scope"), pmRule(), pmLine("Roles")),
			target: pmDoc(pmLine("Scope"), pmLine("Roles")),
			wantBlocks: []richtext.ComparedBlock{
				unchanged("paragraph", "Scope"),
				compared(richtext.BlockChangeDeleted, "horizontalRule"),
				unchanged("paragraph", "Roles"),
			},
			wantChanged: 1,
		},
		{
			name:   "empty base",
			base:   "",
			target: pmDoc(pmLine("Scope"), pmLine("Roles")),
			wantBlocks: []richtext.ComparedBlock{
				inserted("paragraph", "Scope"),
				inserted("paragraph", "Roles"),
			},
			wantChanged: 2,
		},
		{
			name:   "empty target",
			base:   pmDoc(pmLine("Scope"), pmLine("Roles")),
			target: `{"type":"doc"}`,
			wantBlocks: []richtext.ComparedBlock{
				deleted("paragraph", "Scope"),
				deleted("paragraph", "Roles"),
			},
			wantChanged: 2,
		},
		{
			name:       "both empty",
			base:       `{"type":"doc","content":[{"type":"paragraph"}]}`,
			target:     "",
			wantBlocks: []richtext.ComparedBlock{},
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				comparison, err := richtext.CompareContent(tt.base, tt.target)
				require.NoError(t, err)

				assert.Equal(t, tt.wantBlocks, comparison.Blocks)
				assert.Equal(t, tt.wantChanged, comparison.ChangedBlockCount)
			},
		)
	}
}

func TestCompareContent_InvalidContent(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		base   string
		target string
	}{
		{name: "invalid base", base: "{", target: pmDoc(pmLine("Scope"))},
		{name: "invalid target", base: pmDoc(pmLine("Scope")), target: "not json"},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				_, err := richtext.CompareContent(tt.base, tt.target)
				require.Error(t, err)
			},
		)
	}
}

func TestCompareContent_LargeRewritePairsByPosition(t *testing.T) {
	t.Parallel()

	const count = 1500

	base := make([]map[string]any, count)
	target := make([]map[string]any, count)

	for i := range count {
		base[i] = pmLine(fmt.Sprintf("Control %d applies to all systems.", i))
		target[i] = pmLine(fmt.Sprintf("Control %d applies to all servers.", i))
	}

	comparison, err := richtext.CompareContent(pmDoc(base...), pmDoc(target...))
	require.NoError(t, err)

	require.Len(t, comparison.Blocks, count)
	assert.Equal(t, count, comparison.ChangedBlockCount)

	for i, block := range comparison.Blocks {
		assert.Equal(
			t,
			changed(
				"paragraph",
				eq(fmt.Sprintf("Control %d applies to all ", i)),
				del("systems"),
				ins("servers"),
				eq("."),
			),
			block,
		)
	}
}

func TestCompareContent_LongBlocksFallBackToBlockLevel(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		words  int
		change func(i int) bool
	}{
		{
			name:  "too many words",
			words: 12_000,
			change: func(i int) bool {
				return i == 6000
			},
		},
		{
			name:  "too many word changes",
			words: 3000,
			change: func(i int) bool {
				return i%2 == 1
			},
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				baseWords := make([]string, tt.words)
				targetWords := make([]string, tt.words)

				for i := range tt.words {
					baseWords[i] = fmt.Sprintf("word%d", i)
					targetWords[i] = baseWords[i]

					if tt.change(i) {
						targetWords[i] = fmt.Sprintf("term%d", i)
					}
				}

				baseText := strings.Join(baseWords, " ")
				targetText := strings.Join(targetWords, " ")

				comparison, err := richtext.CompareContent(pmDoc(pmLine(baseText)), pmDoc(pmLine(targetText)))
				require.NoError(t, err)

				assert.Equal(
					t,
					[]richtext.ComparedBlock{
						changed("paragraph", del(baseText), ins(targetText)),
					},
					comparison.Blocks,
				)
				assert.Equal(t, 1, comparison.ChangedBlockCount)
			},
		)
	}
}
