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

package verify

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const verifyMutation = `
mutation FindingVerify($input: VerifyFindingInput!) {
  verifyFinding(input: $input) {
    finding {
      id
      status
      verifications {
        verifier {
          id
          fullName
        }
        result
        notes
        verifiedAt
      }
    }
  }
}
`

const (
	resultEffective    = "EFFECTIVE"
	resultNotEffective = "NOT_EFFECTIVE"
)

type verifyResponse struct {
	VerifyFinding struct {
		Finding struct {
			ID            string `json:"id"`
			Status        string `json:"status"`
			Verifications []struct {
				Verifier struct {
					ID       string `json:"id"`
					FullName string `json:"fullName"`
				} `json:"verifier"`
				Result     string `json:"result"`
				Notes      string `json:"notes"`
				VerifiedAt string `json:"verifiedAt"`
			} `json:"verifications"`
		} `json:"finding"`
	} `json:"verifyFinding"`
}

func NewCmdVerify(f *cmdutil.Factory) *cobra.Command {
	var (
		flagResult string
		flagNotes  string
		flagOutput *string
	)

	cmd := &cobra.Command{
		Use:   "verify <id>",
		Short: "Verify the corrective action of a finding",
		Long: `Record whether the corrective action of a finding is effective, with you as
the verifier. An effective result closes the finding, and a not-effective
result moves it back to IN_PROGRESS.

The owner of the finding cannot verify it, and a CLOSED, RISK_ACCEPTED or
FALSE_POSITIVE finding cannot be verified. A major or minor nonconformity is
closed only by an effective verification.`,
		Example: `  # Record that the corrective action works, which closes the finding
  prb finding verify <finding-id> --result effective --notes "Access reviews ran on schedule for two quarters"

  # Record that the corrective action does not work yet
  prb finding verify <finding-id> --result not-effective --notes "Contractors are still missing from the review"

  # Output the finding and its verifications as JSON
  prb finding verify <finding-id> --result effective --notes "Checked the Q3 review" --json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cmdutil.ValidateOutputFlag(flagOutput); err != nil {
				return err
			}

			result, err := parseResult(flagResult)
			if err != nil {
				return err
			}

			if strings.TrimSpace(flagNotes) == "" {
				return fmt.Errorf("invalid --notes value %q: must not be blank", flagNotes)
			}

			client, _, err := f.GraphQLClient(cmdutil.ConsoleEndpoint)
			if err != nil {
				return err
			}

			data, err := client.Do(
				verifyMutation,
				map[string]any{
					"input": map[string]any{
						"findingId": args[0],
						"result":    result,
						"notes":     flagNotes,
					},
				},
			)
			if err != nil {
				return err
			}

			var resp verifyResponse
			if err := json.Unmarshal(data, &resp); err != nil {
				return fmt.Errorf("cannot parse response: %w", err)
			}

			fi := resp.VerifyFinding.Finding

			if *flagOutput == cmdutil.OutputJSON {
				return cmdutil.PrintJSON(f.IOStreams.Out, fi)
			}

			verification := "an effective"
			if result == resultNotEffective {
				verification = "a not-effective"
			}

			_, _ = fmt.Fprintf(
				f.IOStreams.Out,
				"Recorded %s verification of finding %s; status is now %s\n",
				verification,
				fi.ID,
				fi.Status,
			)

			return nil
		},
	}

	cmd.Flags().StringVar(&flagResult, "result", "", "Verification result: effective, not-effective (required)")
	cmd.Flags().StringVar(&flagNotes, "notes", "", "What was checked and what was found (required)")
	flagOutput = cmdutil.AddOutputFlag(cmd)

	_ = cmd.MarkFlagRequired("result")
	_ = cmd.MarkFlagRequired("notes")

	return cmd
}

// parseResult maps a --result value to a FindingVerificationResult. Case is
// ignored, and not-effective may also be written with an underscore.
func parseResult(value string) (string, error) {
	switch {
	case strings.EqualFold(value, "effective"):
		return resultEffective, nil
	case strings.EqualFold(value, "not-effective"), strings.EqualFold(value, "not_effective"):
		return resultNotEffective, nil
	}

	return "", fmt.Errorf(
		"invalid --result value %q: valid values are effective, not-effective",
		value,
	)
}
