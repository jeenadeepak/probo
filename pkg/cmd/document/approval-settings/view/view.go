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

package view

import (
	"encoding/json"
	"fmt"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const viewQuery = `
query DocumentApprovalSettingsView($id: ID!) {
  node(id: $id) {
    __typename
    ... on Organization {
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

type (
	approvalSettings struct {
		BlockSelfApproval bool    `json:"blockSelfApproval"`
		RequireApproval   bool    `json:"requireApproval"`
		MinimumApprovers  int     `json:"minimumApprovers"`
		UpdatedAt         *string `json:"updatedAt"`
	}

	viewResponse struct {
		Node *struct {
			Typename                 string           `json:"__typename"`
			ID                       string           `json:"id"`
			DocumentApprovalSettings approvalSettings `json:"documentApprovalSettings"`
		} `json:"node"`
	}
)

func NewCmdView(f *cmdutil.Factory) *cobra.Command {
	var (
		flagOrg    string
		flagOutput *string
	)

	cmd := &cobra.Command{
		Use:   "view",
		Short: "View the document approval rules",
		Example: `  # View the document approval rules of the default organization
  prb document approval-settings view

  # View them as JSON
  prb document approval-settings view --org <org-id> --json`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cmdutil.ValidateOutputFlag(flagOutput); err != nil {
				return err
			}

			client, hc, err := f.GraphQLClient(cmdutil.ConsoleEndpoint)
			if err != nil {
				return err
			}

			flagOrg, err = cmdutil.ResolveOrganization(flagOrg, hc.Organization)
			if err != nil {
				return err
			}

			data, err := client.Do(
				viewQuery,
				map[string]any{"id": flagOrg},
			)
			if err != nil {
				return err
			}

			var resp viewResponse
			if err := json.Unmarshal(data, &resp); err != nil {
				return fmt.Errorf("cannot parse response: %w", err)
			}

			if resp.Node == nil {
				return fmt.Errorf("organization %s not found", flagOrg)
			}

			if resp.Node.Typename != "Organization" {
				return fmt.Errorf("expected Organization node, got %s", resp.Node.Typename)
			}

			s := resp.Node.DocumentApprovalSettings

			if *flagOutput == cmdutil.OutputJSON {
				return cmdutil.PrintJSON(f.IOStreams.Out, s)
			}

			out := f.IOStreams.Out

			bold := lipgloss.NewStyle().Bold(true)
			label := lipgloss.NewStyle().Foreground(lipgloss.Color("242")).Width(22)

			_, _ = fmt.Fprintf(out, "%s\n\n", bold.Render("Document approval settings"))

			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Organization:"), resp.Node.ID)
			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Block self-approval:"), yesNo(s.BlockSelfApproval))
			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Require approval:"), yesNo(s.RequireApproval))
			_, _ = fmt.Fprintf(out, "%s%d\n", label.Render("Minimum approvers:"), s.MinimumApprovers)

			_, _ = fmt.Fprintln(out)

			if s.UpdatedAt != nil {
				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Updated:"), cmdutil.FormatTime(*s.UpdatedAt))
			} else {
				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Updated:"), "never, the defaults apply")
			}

			return nil
		},
	}

	cmdutil.AddOrganizationFlag(cmd, &flagOrg, "Organization ID")
	flagOutput = cmdutil.AddOutputFlag(cmd)

	return cmd
}

func yesNo(value bool) string {
	if value {
		return "Yes"
	}

	return "No"
}
