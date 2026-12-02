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
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const compareQuery = `
query DocumentCompare($id: ID!, $baseVersionId: ID) {
  node(id: $id) {
    __typename
    ... on DocumentVersion {
      id
      title
      major
      minor
      changes(baseVersionId: $baseVersionId) {
        baseVersion {
          id
          title
          major
          minor
          changelog
        }
        version {
          id
          title
          major
          minor
          changelog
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

// unchangedContext is the number of unchanged blocks shown around a change.
const unchangedContext = 1

type (
	comparedVersion struct {
		ID        string `json:"id"`
		Title     string `json:"title"`
		Major     int    `json:"major"`
		Minor     int    `json:"minor"`
		Changelog string `json:"changelog"`
	}

	propertyChange struct {
		Property string `json:"property"`
		OldValue string `json:"oldValue"`
		NewValue string `json:"newValue"`
	}

	textSegment struct {
		Change string `json:"change"`
		Text   string `json:"text"`
	}

	comparisonBlock struct {
		Change       string        `json:"change"`
		BlockType    string        `json:"blockType"`
		HeadingLevel *int          `json:"headingLevel"`
		Segments     []textSegment `json:"segments"`
	}

	comparison struct {
		BaseVersion       comparedVersion   `json:"baseVersion"`
		Version           comparedVersion   `json:"version"`
		PropertyChanges   []propertyChange  `json:"propertyChanges"`
		Blocks            []comparisonBlock `json:"blocks"`
		ChangedBlockCount int               `json:"changedBlockCount"`
	}

	compareResponse struct {
		Node *struct {
			Typename string      `json:"__typename"`
			ID       string      `json:"id"`
			Title    string      `json:"title"`
			Major    int         `json:"major"`
			Minor    int         `json:"minor"`
			Changes  *comparison `json:"changes"`
		} `json:"node"`
	}
)

func NewCmdCompare(f *cmdutil.Factory) *cobra.Command {
	var (
		flagBase   string
		flagOutput *string
	)

	cmd := &cobra.Command{
		Use:   "compare <version-id>",
		Short: "Compare a document version with an earlier version",
		Long: `Compare a document version with another version of the same document.

Without --base, the version is compared with the most recent earlier version
that was approved, or else the most recent earlier published version.

The text output lists the title, type and classification changes, then the
content block by block (paragraphs, headings, list items, table cells, code
blocks). Each block starts with a marker:

  "+ "  the block is only in the compared version
  "- "  the block is only in the base version
  "~ "  the block changed: [+text+] was inserted and [-text-] was deleted
  "  "  the block is unchanged; long runs of unchanged blocks are folded

Formatting changes are not shown. Use --output json for the full comparison,
or null when there is nothing to compare with.`,
		Example: `  # Compare a version with the version it is compared with by default
  prb document compare <version-id>

  # Compare two versions of the same document
  prb document compare <version-id> --base <base-version-id>`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cmdutil.ValidateOutputFlag(flagOutput); err != nil {
				return err
			}

			client, _, err := f.GraphQLClient(cmdutil.ConsoleEndpoint)
			if err != nil {
				return err
			}

			variables := map[string]any{"id": args[0]}
			if flagBase != "" {
				variables["baseVersionId"] = flagBase
			}

			data, err := client.Do(compareQuery, variables)
			if err != nil {
				return err
			}

			var resp compareResponse
			if err := json.Unmarshal(data, &resp); err != nil {
				return fmt.Errorf("cannot parse response: %w", err)
			}

			if resp.Node == nil {
				return fmt.Errorf("document version %s not found", args[0])
			}

			if resp.Node.Typename != "DocumentVersion" {
				return fmt.Errorf("expected DocumentVersion node, got %s", resp.Node.Typename)
			}

			if *flagOutput == cmdutil.OutputJSON {
				return cmdutil.PrintJSON(f.IOStreams.Out, resp.Node.Changes)
			}

			if resp.Node.Changes == nil {
				_, _ = fmt.Fprintf(
					f.IOStreams.Out,
					"Version %d.%d has no earlier approved or published version to compare with.\n",
					resp.Node.Major,
					resp.Node.Minor,
				)

				return nil
			}

			writeComparison(f.IOStreams.Out, resp.Node.Changes)

			return nil
		},
	}

	cmd.Flags().StringVar(&flagBase, "base", "", "Version of the same document to compare with")
	flagOutput = cmdutil.AddOutputFlag(cmd)

	return cmd
}

func writeComparison(out io.Writer, c *comparison) {
	bold := lipgloss.NewStyle().Bold(true)

	_, _ = fmt.Fprintf(out, "%s\n", bold.Render(c.Version.Title))
	_, _ = fmt.Fprintf(
		out,
		"Version %d.%d compared with version %d.%d: %d changed %s\n",
		c.Version.Major,
		c.Version.Minor,
		c.BaseVersion.Major,
		c.BaseVersion.Minor,
		c.ChangedBlockCount,
		plural(c.ChangedBlockCount, "block", "blocks"),
	)

	if c.Version.Changelog != "" {
		_, _ = fmt.Fprintf(out, "\n%s\n", bold.Render("Changelog:"))
		writeIndented(out, c.Version.Changelog)
	}

	if len(c.PropertyChanges) > 0 {
		_, _ = fmt.Fprintf(out, "\n%s\n", bold.Render("Properties:"))

		for _, change := range c.PropertyChanges {
			_, _ = fmt.Fprintf(out, "  %s: %s -> %s\n", propertyLabel(change.Property), change.OldValue, change.NewValue)
		}
	}

	if len(c.Blocks) > 0 {
		_, _ = fmt.Fprintf(out, "\n%s\n", bold.Render("Content:"))
		writeRedline(out, c.Blocks)
	}
}

func writeIndented(out io.Writer, text string) {
	for line := range strings.SplitSeq(text, "\n") {
		_, _ = fmt.Fprintf(out, "  %s\n", line)
	}
}

func propertyLabel(property string) string {
	switch property {
	case "TITLE":
		return "Title"
	case "DOCUMENT_TYPE":
		return "Type"
	case "CLASSIFICATION":
		return "Classification"
	}

	return property
}

func plural(count int, one string, other string) string {
	if count == 1 {
		return one
	}

	return other
}

// writeRedline prints the blocks with their change markers, folding the
// unchanged blocks that are not next to a change.
func writeRedline(out io.Writer, blocks []comparisonBlock) {
	shown := make([]bool, len(blocks))

	for i, block := range blocks {
		if block.Change == "UNCHANGED" {
			continue
		}

		for j := max(0, i-unchangedContext); j <= min(len(blocks)-1, i+unchangedContext); j++ {
			shown[j] = true
		}
	}

	folded := 0

	fold := func() {
		if folded > 0 {
			_, _ = fmt.Fprintf(out, "  ... %d unchanged %s\n", folded, plural(folded, "block", "blocks"))
			folded = 0
		}
	}

	for i, block := range blocks {
		if !shown[i] {
			folded++
			continue
		}

		fold()
		writeBlock(out, block)
	}

	fold()
}

func writeBlock(out io.Writer, block comparisonBlock) {
	marker, continuation := "  ", "  "

	switch block.Change {
	case "INSERTED":
		marker, continuation = "+ ", "+ "
	case "DELETED":
		marker, continuation = "- ", "- "
	case "CHANGED":
		marker = "~ "
	}

	var text strings.Builder

	text.WriteString(blockPrefix(block))

	for _, segment := range block.Segments {
		switch {
		case block.Change == "CHANGED" && segment.Change == "INSERTED":
			text.WriteString("[+" + segment.Text + "+]")
		case block.Change == "CHANGED" && segment.Change == "DELETED":
			text.WriteString("[-" + segment.Text + "-]")
		default:
			text.WriteString(segment.Text)
		}
	}

	for i, line := range strings.Split(text.String(), "\n") {
		if i == 0 {
			_, _ = fmt.Fprintf(out, "%s%s\n", marker, line)
			continue
		}

		_, _ = fmt.Fprintf(out, "%s%s\n", continuation, line)
	}
}

func blockPrefix(block comparisonBlock) string {
	switch block.BlockType {
	case "heading":
		level := 1
		if block.HeadingLevel != nil {
			level = *block.HeadingLevel
		}

		return strings.Repeat("#", level) + " "
	case "listItem", "taskItem":
		return "* "
	case "tableCell", "tableHeader":
		return "| "
	case "blockquote":
		return "> "
	case "image":
		return "[image] "
	case "file":
		return "[file] "
	case "horizontalRule":
		return "---"
	}

	return ""
}
