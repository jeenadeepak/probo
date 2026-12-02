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

	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const previewQuery = `
query AuditLogRetentionPreview($id: ID!, $mode: AuditLogRetentionMode!, $retentionDays: Int) {
  node(id: $id) {
    __typename
    ... on Organization {
      auditLogRetention {
        expiredEntryCount
      }
      auditLogRetentionPreview(mode: $mode, retentionDays: $retentionDays) {
        effectiveRetentionDays
        cutoff
        entryCount
      }
    }
  }
}
`

const updateMutation = `
mutation AuditLogRetentionUpdate($input: UpdateAuditLogRetentionInput!) {
  updateAuditLogRetention(input: $input) {
    auditLogRetention {
      mode
      retentionDays
      effectiveRetentionDays
      cutoff
      expiredEntryCount
    }
  }
}
`

type (
	previewResponse struct {
		Node *struct {
			Typename          string `json:"__typename"`
			AuditLogRetention *struct {
				ExpiredEntryCount int `json:"expiredEntryCount"`
			} `json:"auditLogRetention"`
			AuditLogRetentionPreview *struct {
				EffectiveRetentionDays *int    `json:"effectiveRetentionDays"`
				Cutoff                 *string `json:"cutoff"`
				EntryCount             int     `json:"entryCount"`
			} `json:"auditLogRetentionPreview"`
		} `json:"node"`
	}

	auditLogRetention struct {
		Mode                   string  `json:"mode"`
		RetentionDays          *int    `json:"retentionDays"`
		EffectiveRetentionDays *int    `json:"effectiveRetentionDays"`
		Cutoff                 *string `json:"cutoff"`
		ExpiredEntryCount      int     `json:"expiredEntryCount"`
	}

	updateResponse struct {
		UpdateAuditLogRetention struct {
			AuditLogRetention auditLogRetention `json:"auditLogRetention"`
		} `json:"updateAuditLogRetention"`
	}
)

func NewCmdUpdate(f *cmdutil.Factory) *cobra.Command {
	var (
		flagOrg           string
		flagDays          int
		flagKeepAll       bool
		flagServerDefault bool
		flagYes           bool
		flagOutput        *string
	)

	cmd := &cobra.Command{
		Use:   "update",
		Short: "Change how long the organization keeps audit log entries",
		Long: `Change how long the organization keeps audit log entries.

Pass exactly one of --days, --keep-all or --server-default. Entries older
than the new period are deleted at the next run and cannot be recovered.
When the change deletes more entries than the current setting, the command
shows how many and asks for confirmation, unless --yes is set.`,
		Example: `  prb audit-log retention update --days 365
  prb audit-log retention update --keep-all
  prb audit-log retention update --server-default --org <id>`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cmdutil.ValidateOutputFlag(flagOutput); err != nil {
				return err
			}

			var (
				mode          string
				retentionDays *int
			)

			switch {
			case flagKeepAll:
				mode = "KEEP_ALL"
			case flagServerDefault:
				mode = "SERVER_DEFAULT"
			default:
				mode = "DELETE_AFTER"
				retentionDays = &flagDays
			}

			client, hc, err := f.GraphQLClient(cmdutil.ConnectEndpoint)
			if err != nil {
				return err
			}

			flagOrg, err = cmdutil.ResolveOrganization(flagOrg, hc.Organization)
			if err != nil {
				return err
			}

			data, err := client.Do(
				previewQuery,
				map[string]any{
					"id":            flagOrg,
					"mode":          mode,
					"retentionDays": retentionDays,
				},
			)
			if err != nil {
				return err
			}

			var preview previewResponse
			if err := json.Unmarshal(data, &preview); err != nil {
				return fmt.Errorf("cannot parse response: %w", err)
			}

			node := preview.Node
			if node == nil || node.AuditLogRetention == nil || node.AuditLogRetentionPreview == nil {
				return fmt.Errorf("organization %s not found", flagOrg)
			}

			if next := node.AuditLogRetentionPreview; next.Cutoff != nil &&
				next.EntryCount > node.AuditLogRetention.ExpiredEntryCount &&
				!flagYes {
				prompt := fmt.Sprintf(
					"This deletes %s recorded before %s at the next run. Deleted entries cannot be recovered.",
					auditLogEntries(next.EntryCount),
					cmdutil.FormatTime(*next.Cutoff),
				)

				if !f.IOStreams.IsInteractive() {
					return fmt.Errorf("%s Use --yes to confirm", prompt)
				}

				var confirmed bool

				err := huh.NewConfirm().
					Title(prompt + " Continue?").
					Value(&confirmed).
					Run()
				if err != nil {
					return err
				}

				if !confirmed {
					return nil
				}
			}

			data, err = client.Do(
				updateMutation,
				map[string]any{
					"input": map[string]any{
						"organizationId": flagOrg,
						"mode":           mode,
						"retentionDays":  retentionDays,
					},
				},
			)
			if err != nil {
				return err
			}

			var resp updateResponse
			if err := json.Unmarshal(data, &resp); err != nil {
				return fmt.Errorf("cannot parse response: %w", err)
			}

			r := resp.UpdateAuditLogRetention.AuditLogRetention

			if *flagOutput == cmdutil.OutputJSON {
				return cmdutil.PrintJSON(f.IOStreams.Out, r)
			}

			out := f.IOStreams.Out

			if r.EffectiveRetentionDays == nil {
				_, _ = fmt.Fprintln(out, "Audit log entries are kept forever.")

				return nil
			}

			_, _ = fmt.Fprintf(out, "Audit log entries are kept for %d days.\n", *r.EffectiveRetentionDays)

			if r.Cutoff != nil && r.ExpiredEntryCount > 0 {
				_, _ = fmt.Fprintf(
					out,
					"The next run deletes %s recorded before %s.\n",
					auditLogEntries(r.ExpiredEntryCount),
					cmdutil.FormatTime(*r.Cutoff),
				)
			}

			return nil
		},
	}

	cmdutil.AddOrganizationFlag(cmd, &flagOrg, "Organization ID")
	cmd.Flags().IntVar(&flagDays, "days", 0, "Delete entries older than this many days")
	cmd.Flags().BoolVar(&flagKeepAll, "keep-all", false, "Never delete entries")
	cmd.Flags().BoolVar(&flagServerDefault, "server-default", false, "Follow the server setting")
	cmd.Flags().BoolVarP(&flagYes, "yes", "y", false, "Skip confirmation prompt")
	cmd.MarkFlagsMutuallyExclusive("days", "keep-all", "server-default")
	cmd.MarkFlagsOneRequired("days", "keep-all", "server-default")
	flagOutput = cmdutil.AddOutputFlag(cmd)

	return cmd
}

func auditLogEntries(count int) string {
	if count == 1 {
		return "1 audit log entry"
	}

	return fmt.Sprintf("%d audit log entries", count)
}
