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

package accept

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const acceptMutation = `
mutation TreatmentPlanAccept($input: RecordTreatmentPlanAcceptanceInput!) {
  recordTreatmentPlanAcceptance(input: $input) {
    treatmentPlan {
      id
      acceptance {
        approver {
          id
          fullName
        }
        justification
        conditions
        acceptedAt
        expiresAt
      }
    }
  }
}
`

type (
	acceptance struct {
		Approver struct {
			ID       string `json:"id"`
			FullName string `json:"fullName"`
		} `json:"approver"`
		Justification string  `json:"justification"`
		Conditions    *string `json:"conditions"`
		AcceptedAt    string  `json:"acceptedAt"`
		ExpiresAt     *string `json:"expiresAt"`
	}

	acceptResponse struct {
		RecordTreatmentPlanAcceptance struct {
			TreatmentPlan struct {
				ID         string      `json:"id"`
				Acceptance *acceptance `json:"acceptance"`
			} `json:"treatmentPlan"`
		} `json:"recordTreatmentPlanAcceptance"`
	}
)

func NewCmdAccept(f *cmdutil.Factory) *cobra.Command {
	var (
		flagJustification string
		flagConditions    string
		flagExpiresAt     string
		flagOutput        *string
	)

	cmd := &cobra.Command{
		Use:   "accept <id>",
		Short: "Sign off an accepted treatment plan",
		Long:  "Record your sign-off of a treatment plan whose treatment is ACCEPTED. It replaces any previous sign-off. The plan owner cannot sign off their own plan.",
		Args:  cobra.ExactArgs(1),
		Example: `  # Sign off an accepted treatment plan
  prb treatment-plan accept <id> --justification "Residual risk is within appetite"

  # Sign off with conditions and an expiry date
  prb treatment-plan accept <id> --justification "Compensating controls are in place" --conditions "Review after the next audit" --expires-at 2027-06-30

  # Print the recorded sign-off as JSON
  prb treatment-plan accept <id> --justification "Residual risk is within appetite" --json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cmdutil.ValidateOutputFlag(flagOutput); err != nil {
				return err
			}

			if strings.TrimSpace(flagJustification) == "" {
				return fmt.Errorf("justification is required; pass --justification")
			}

			input := map[string]any{
				"treatmentPlanId": args[0],
				"justification":   flagJustification,
			}

			if flagConditions != "" {
				input["conditions"] = flagConditions
			}

			if flagExpiresAt != "" {
				expiresAt, err := normalizeDatetime(flagExpiresAt)
				if err != nil {
					return fmt.Errorf("invalid --expires-at: %w", err)
				}

				input["expiresAt"] = expiresAt
			}

			client, _, err := f.GraphQLClient(cmdutil.ConsoleEndpoint)
			if err != nil {
				return err
			}

			data, err := client.Do(
				acceptMutation,
				map[string]any{"input": input},
			)
			if err != nil {
				return err
			}

			var resp acceptResponse
			if err := json.Unmarshal(data, &resp); err != nil {
				return fmt.Errorf("cannot parse response: %w", err)
			}

			p := resp.RecordTreatmentPlanAcceptance.TreatmentPlan

			if *flagOutput == cmdutil.OutputJSON {
				return cmdutil.PrintJSON(f.IOStreams.Out, p)
			}

			_, _ = fmt.Fprintf(
				f.IOStreams.Out,
				"Recorded acceptance of treatment plan %s\n",
				p.ID,
			)

			return nil
		},
	}

	cmd.Flags().StringVar(&flagJustification, "justification", "", "Why the risk is accepted (required)")
	cmd.Flags().StringVar(&flagConditions, "conditions", "", "Conditions attached to the acceptance")
	cmd.Flags().StringVar(&flagExpiresAt, "expires-at", "", "When the acceptance must be reviewed (YYYY-MM-DD or RFC3339)")
	flagOutput = cmdutil.AddOutputFlag(cmd)

	_ = cmd.MarkFlagRequired("justification")

	return cmd
}

func normalizeDatetime(value string) (string, error) {
	if _, err := time.Parse(time.RFC3339, value); err == nil {
		return value, nil
	}

	parsed, err := time.Parse(time.DateOnly, value)
	if err != nil {
		return "", fmt.Errorf("use YYYY-MM-DD or RFC3339")
	}

	return parsed.Format(time.RFC3339), nil
}
