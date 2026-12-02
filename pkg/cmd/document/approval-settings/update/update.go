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

package update

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const updateMutation = `
mutation DocumentApprovalSettingsUpdate($input: UpdateDocumentApprovalSettingsInput!) {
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

type (
	approvalSettings struct {
		BlockSelfApproval bool    `json:"blockSelfApproval"`
		RequireApproval   bool    `json:"requireApproval"`
		MinimumApprovers  int     `json:"minimumApprovers"`
		UpdatedAt         *string `json:"updatedAt"`
	}

	updateResponse struct {
		UpdateDocumentApprovalSettings struct {
			DocumentApprovalSettings approvalSettings `json:"documentApprovalSettings"`
		} `json:"updateDocumentApprovalSettings"`
	}
)

func NewCmdUpdate(f *cmdutil.Factory) *cobra.Command {
	var (
		flagOrg               string
		flagBlockSelfApproval bool
		flagRequireApproval   bool
		flagMinimumApprovers  int
		flagOutput            *string
	)

	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update the document approval rules",
		Long: `Update the document approval rules of the organization. Only the
flags that are passed change; the other rules keep their value. Only
owners can change the rules.

While approval is required, minor versions cannot be published, as they
cannot be sent for approval.`,
		Example: `  # Block self-approval and require two approvers on every request
  prb document approval-settings update --block-self-approval --minimum-approvers 2

  # Require an approval for every published version
  prb document approval-settings update --require-approval

  # Publish minor versions and versions without approvers directly again
  prb document approval-settings update --require-approval=false`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cmdutil.ValidateOutputFlag(flagOutput); err != nil {
				return err
			}

			input := map[string]any{}

			if cmd.Flags().Changed("block-self-approval") {
				input["blockSelfApproval"] = flagBlockSelfApproval
			}

			if cmd.Flags().Changed("require-approval") {
				input["requireApproval"] = flagRequireApproval
			}

			if cmd.Flags().Changed("minimum-approvers") {
				input["minimumApprovers"] = flagMinimumApprovers
			}

			if len(input) == 0 {
				return fmt.Errorf("at least one field must be specified for update; pass --block-self-approval, --require-approval or --minimum-approvers")
			}

			client, hc, err := f.GraphQLClient(cmdutil.ConsoleEndpoint)
			if err != nil {
				return err
			}

			flagOrg, err = cmdutil.ResolveOrganization(flagOrg, hc.Organization)
			if err != nil {
				return err
			}

			input["organizationId"] = flagOrg

			data, err := client.Do(
				updateMutation,
				map[string]any{"input": input},
			)
			if err != nil {
				return err
			}

			var resp updateResponse
			if err := json.Unmarshal(data, &resp); err != nil {
				return fmt.Errorf("cannot parse response: %w", err)
			}

			s := resp.UpdateDocumentApprovalSettings.DocumentApprovalSettings

			if *flagOutput == cmdutil.OutputJSON {
				return cmdutil.PrintJSON(f.IOStreams.Out, s)
			}

			out := f.IOStreams.Out

			_, _ = fmt.Fprintf(out, "Updated document approval settings for organization %s\n", flagOrg)
			_, _ = fmt.Fprintf(out, "Block self-approval: %s\n", yesNo(s.BlockSelfApproval))
			_, _ = fmt.Fprintf(out, "Require approval: %s\n", yesNo(s.RequireApproval))
			_, _ = fmt.Fprintf(out, "Minimum approvers: %d\n", s.MinimumApprovers)

			return nil
		},
	}

	cmdutil.AddOrganizationFlag(cmd, &flagOrg, "Organization ID")
	cmd.Flags().BoolVar(
		&flagBlockSelfApproval,
		"block-self-approval",
		false,
		"Block self-approval: the member who requests an approval cannot be one of its approvers",
	)
	cmd.Flags().BoolVar(
		&flagRequireApproval,
		"require-approval",
		false,
		"Require an approval for every published version",
	)
	cmd.Flags().IntVar(
		&flagMinimumApprovers,
		"minimum-approvers",
		0,
		"Fewest approvers an approval request must list (1 to 100)",
	)
	flagOutput = cmdutil.AddOutputFlag(cmd)

	return cmd
}

func yesNo(value bool) string {
	if value {
		return "Yes"
	}

	return "No"
}
