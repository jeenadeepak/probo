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
query AuditLogRetentionView($id: ID!) {
  node(id: $id) {
    __typename
    ... on Organization {
      auditLogRetention {
        mode
        retentionDays
        effectiveRetentionDays
        serverDefaultRetentionDays
        maxRetentionDays
        minRetentionDays
        maxSelectableRetentionDays
        cutoff
        expiredEntryCount
        lastPurge {
          entryId
          ranAt
          cutoff
          deletedCount
        }
        updatedAt
        updatedBy {
          fullName
        }
      }
    }
  }
}
`

type (
	lastPurge struct {
		EntryID      string `json:"entryId"`
		RanAt        string `json:"ranAt"`
		Cutoff       string `json:"cutoff"`
		DeletedCount int    `json:"deletedCount"`
	}

	auditLogRetention struct {
		Mode                       string     `json:"mode"`
		RetentionDays              *int       `json:"retentionDays"`
		EffectiveRetentionDays     *int       `json:"effectiveRetentionDays"`
		ServerDefaultRetentionDays *int       `json:"serverDefaultRetentionDays"`
		MaxRetentionDays           *int       `json:"maxRetentionDays"`
		MinRetentionDays           int        `json:"minRetentionDays"`
		MaxSelectableRetentionDays int        `json:"maxSelectableRetentionDays"`
		Cutoff                     *string    `json:"cutoff"`
		ExpiredEntryCount          int        `json:"expiredEntryCount"`
		LastPurge                  *lastPurge `json:"lastPurge"`
		UpdatedAt                  *string    `json:"updatedAt"`
		UpdatedBy                  *struct {
			FullName string `json:"fullName"`
		} `json:"updatedBy"`
	}

	viewResponse struct {
		Node *struct {
			Typename          string             `json:"__typename"`
			AuditLogRetention *auditLogRetention `json:"auditLogRetention"`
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
		Short: "View how long the organization keeps audit log entries",
		Example: `  prb audit-log retention view
  prb audit-log retention view --org <id> --output json`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cmdutil.ValidateOutputFlag(flagOutput); err != nil {
				return err
			}

			client, hc, err := f.GraphQLClient(cmdutil.ConnectEndpoint)
			if err != nil {
				return err
			}

			flagOrg, err = cmdutil.ResolveOrganization(flagOrg, hc.Organization)
			if err != nil {
				return err
			}

			data, err := client.Do(viewQuery, map[string]any{"id": flagOrg})
			if err != nil {
				return err
			}

			var resp viewResponse
			if err := json.Unmarshal(data, &resp); err != nil {
				return fmt.Errorf("cannot parse response: %w", err)
			}

			if resp.Node == nil || resp.Node.AuditLogRetention == nil {
				return fmt.Errorf("organization %s not found", flagOrg)
			}

			if resp.Node.Typename != "Organization" {
				return fmt.Errorf("expected Organization node, got %s", resp.Node.Typename)
			}

			r := resp.Node.AuditLogRetention

			if *flagOutput == cmdutil.OutputJSON {
				return cmdutil.PrintJSON(f.IOStreams.Out, r)
			}

			out := f.IOStreams.Out
			bold := lipgloss.NewStyle().Bold(true)
			label := lipgloss.NewStyle().Foreground(lipgloss.Color("242")).Width(22)

			_, _ = fmt.Fprintf(out, "%s\n\n", bold.Render("Audit Log Retention"))
			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Setting:"), setting(r))
			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Entries kept:"), days(r.EffectiveRetentionDays, "forever"))
			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Server default:"), days(r.ServerDefaultRetentionDays, "keep all entries"))
			_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Server maximum:"), days(r.MaxRetentionDays, "none"))

			if r.Cutoff != nil {
				_, _ = fmt.Fprintf(
					out,
					"%s%s recorded before %s\n",
					label.Render("Next run deletes:"),
					entries(r.ExpiredEntryCount),
					cmdutil.FormatTime(*r.Cutoff),
				)
			}

			if r.LastPurge != nil {
				_, _ = fmt.Fprintf(
					out,
					"%s%s, %s recorded before %s\n",
					label.Render("Last deletion:"),
					cmdutil.FormatTime(r.LastPurge.RanAt),
					entries(r.LastPurge.DeletedCount),
					cmdutil.FormatTime(r.LastPurge.Cutoff),
				)
			}

			if r.UpdatedAt != nil {
				updated := cmdutil.FormatTime(*r.UpdatedAt)
				if r.UpdatedBy != nil {
					updated += " by " + r.UpdatedBy.FullName
				}

				_, _ = fmt.Fprintf(out, "%s%s\n", label.Render("Updated:"), updated)
			}

			return nil
		},
	}

	cmdutil.AddOrganizationFlag(cmd, &flagOrg, "Organization ID")
	flagOutput = cmdutil.AddOutputFlag(cmd)

	return cmd
}

func setting(r *auditLogRetention) string {
	switch r.Mode {
	case "KEEP_ALL":
		return "Keep all entries"
	case "DELETE_AFTER":
		return "Delete entries older than " + days(r.RetentionDays, "")
	default:
		return "Server setting"
	}
}

func days(value *int, none string) string {
	if value == nil {
		return none
	}

	if *value == 1 {
		return "1 day"
	}

	return fmt.Sprintf("%d days", *value)
}

func entries(count int) string {
	if count == 1 {
		return "1 entry"
	}

	return fmt.Sprintf("%d entries", count)
}
