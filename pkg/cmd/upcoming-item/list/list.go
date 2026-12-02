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

package list

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const listQuery = `
query UpcomingItemList($id: ID!, $filter: UpcomingItemFilter) {
  node(id: $id) {
    __typename
    ... on Organization {
      upcomingItems(filter: $filter) {
        capped
        items {
          type
          date
          title
          status
          record {
            __typename
            id
          }
        }
      }
    }
  }
}
`

var upcomingItemTypes = []string{
	"TASK_DEADLINE",
	"EVIDENCE_DUE",
	"CONTROL_TEST_DUE",
	"OBLIGATION_DUE",
	"FINDING_DUE",
	"PROCESSING_ACTIVITY_REVIEW",
	"AI_SYSTEM_REVIEW",
	"DOCUMENT_APPROVAL",
	"DOCUMENT_SIGNATURE",
}

type (
	upcomingItemRecord struct {
		Typename string `json:"__typename"`
		ID       string `json:"id"`
	}

	upcomingItem struct {
		Type   string             `json:"type"`
		Date   string             `json:"date"`
		Title  string             `json:"title"`
		Status *string            `json:"status"`
		Record upcomingItemRecord `json:"record"`
	}

	listResponse struct {
		Node *struct {
			Typename      string `json:"__typename"`
			UpcomingItems *struct {
				Capped bool           `json:"capped"`
				Items  []upcomingItem `json:"items"`
			} `json:"upcomingItems"`
		} `json:"node"`
	}
)

func NewCmdList(f *cmdutil.Factory) *cobra.Command {
	var (
		flagOrg      string
		flagAssignee string
		flagTypes    []string
		flagFrom     string
		flagTo       string
		flagOutput   *string
	)

	cmd := &cobra.Command{
		Use:     "list",
		Short:   "List the dated items of a member",
		Aliases: []string{"ls"},
		Example: `  # List your overdue items and the next 90 days
  prb upcoming-item list --org <organization-id>

  # List the task deadlines and findings due in January as JSON
  prb upcoming ls --org <organization-id> --type TASK_DEADLINE,FINDING_DUE --from 2027-01-01 --to 2027-01-31 --json

  # List the items of another member
  prb upcoming-item list --org <organization-id> --assignee <profile-id>`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cmdutil.ValidateOutputFlag(flagOutput); err != nil {
				return err
			}

			filter := map[string]any{}

			if flagAssignee != "" {
				filter["assigneeId"] = flagAssignee
			}

			if len(flagTypes) > 0 {
				for _, itemType := range flagTypes {
					if err := cmdutil.ValidateEnum("type", itemType, upcomingItemTypes); err != nil {
						return err
					}
				}

				filter["types"] = flagTypes
			}

			if flagFrom != "" {
				from, err := time.Parse(time.DateOnly, flagFrom)
				if err != nil {
					return fmt.Errorf("invalid --from %q: use YYYY-MM-DD", flagFrom)
				}

				filter["from"] = from.Format(time.RFC3339)
			}

			if flagTo != "" {
				to, err := time.Parse(time.DateOnly, flagTo)
				if err != nil {
					return fmt.Errorf("invalid --to %q: use YYYY-MM-DD", flagTo)
				}

				filter["to"] = to.AddDate(0, 0, 1).Format(time.RFC3339)
			}

			client, hc, err := f.GraphQLClient(cmdutil.ConsoleEndpoint)
			if err != nil {
				return err
			}

			flagOrg, err = cmdutil.ResolveOrganization(flagOrg, hc.Organization)
			if err != nil {
				return err
			}

			variables := map[string]any{
				"id": flagOrg,
			}

			if len(filter) > 0 {
				variables["filter"] = filter
			}

			data, err := client.Do(listQuery, variables)
			if err != nil {
				return err
			}

			var resp listResponse
			if err := json.Unmarshal(data, &resp); err != nil {
				return fmt.Errorf("cannot parse response: %w", err)
			}

			if resp.Node == nil {
				return fmt.Errorf("organization %s not found", flagOrg)
			}

			if resp.Node.Typename != "Organization" {
				return fmt.Errorf("expected Organization node, got %s", resp.Node.Typename)
			}

			if resp.Node.UpcomingItems == nil {
				return fmt.Errorf("cannot parse response: response has no upcomingItems field")
			}

			items := resp.Node.UpcomingItems.Items

			if err := cmdutil.PrintList(
				f.IOStreams,
				*flagOutput,
				items,
				len(items),
				cmdutil.ListView[upcomingItem]{
					Empty:   "No upcoming items found.",
					Noun:    "upcoming items",
					Headers: []string{"TYPE", "DATE", "TITLE", "STATUS", "RECORD"},
					Row: func(item upcomingItem) ([]string, error) {
						status := "-"
						if item.Status != nil {
							status = *item.Status
						}

						return []string{
							item.Type,
							cmdutil.FormatUTCDay(item.Date),
							item.Title,
							status,
							item.Record.ID,
						}, nil
					},
				},
			); err != nil {
				return err
			}

			if resp.Node.UpcomingItems.Capped {
				_, _ = fmt.Fprintf(
					f.IOStreams.ErrOut,
					"\nShowing the first %d upcoming items; narrow --from and --to to see the rest\n",
					len(items),
				)
			}

			return nil
		},
	}

	cmdutil.AddOrganizationFlag(cmd, &flagOrg, "Organization ID")
	cmd.Flags().StringVar(&flagAssignee, "assignee", "", "Profile ID of the member whose items to list (defaults to you)")
	cmd.Flags().StringSliceVar(&flagTypes, "type", nil, "Filter by item type (repeatable or comma-separated): TASK_DEADLINE, EVIDENCE_DUE, CONTROL_TEST_DUE, OBLIGATION_DUE, FINDING_DUE, PROCESSING_ACTIVITY_REVIEW, AI_SYSTEM_REVIEW, DOCUMENT_APPROVAL, DOCUMENT_SIGNATURE")
	cmd.Flags().StringVar(&flagFrom, "from", "", "Include items on or after this UTC date (YYYY-MM-DD); every overdue item when unset")
	cmd.Flags().StringVar(&flagTo, "to", "", "Include items on or before this UTC date (YYYY-MM-DD); 90 days after --from or today when unset")
	flagOutput = cmdutil.AddOutputFlag(cmd)

	return cmd
}
