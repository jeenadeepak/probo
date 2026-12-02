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

package console_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/testutil"
)

const importRisksMutation = `
	mutation ImportRisks($input: ImportRisksInput!) {
		importRisks(input: $input) {
			riskEdges {
				node {
					id
					referenceId
					name
					category
					description
					note
				}
			}
			errors {
				row
				field
				code
				message
			}
		}
	}
`

type importRisksResult struct {
	ImportRisks struct {
		RiskEdges []struct {
			Node struct {
				ID          string  `json:"id"`
				ReferenceID string  `json:"referenceId"`
				Name        string  `json:"name"`
				Category    string  `json:"category"`
				Description *string `json:"description"`
				Note        string  `json:"note"`
			} `json:"node"`
		} `json:"riskEdges"`
		Errors []struct {
			Row     int    `json:"row"`
			Field   string `json:"field"`
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"errors"`
	} `json:"importRisks"`
}

func countRisks(t *testing.T, client *testutil.Client) int {
	t.Helper()

	var result struct {
		Node struct {
			Risks struct {
				TotalCount int `json:"totalCount"`
			} `json:"risks"`
		} `json:"node"`
	}

	err := client.Execute(
		`query($id: ID!) { node(id: $id) { ... on Organization { risks(first: 1) { totalCount } } } }`,
		map[string]any{"id": client.GetOrganizationID().String()},
		&result,
	)
	require.NoError(t, err)

	return result.Node.Risks.TotalCount
}

func TestRisk_Import(t *testing.T) {
	t.Parallel()

	t.Run(
		"creates every risk of the register",
		func(t *testing.T) {
			t.Parallel()

			owner := testutil.NewClient(t, testutil.RoleOwner)

			var result importRisksResult

			err := owner.Execute(
				importRisksMutation,
				map[string]any{
					"input": map[string]any{
						"organizationId": owner.GetOrganizationID().String(),
						"risks": []map[string]any{
							{
								"name":        "Cloud region outage",
								"category":    "Availability",
								"description": "The primary region of Acme Cloud is down for a day",
								"note":        "Reviewed by Jane Doe",
							},
							{"name": "Phishing of an administrator", "category": "Security"},
						},
					},
				},
				&result,
			)
			require.NoError(t, err)

			assert.Empty(t, result.ImportRisks.Errors)
			require.Len(t, result.ImportRisks.RiskEdges, 2)

			first := result.ImportRisks.RiskEdges[0].Node
			assert.Regexp(t, `^RSK-\d{3,}$`, first.ReferenceID)
			assert.Equal(t, "Cloud region outage", first.Name)
			assert.Equal(t, "Availability", first.Category)
			require.NotNil(t, first.Description)
			assert.Equal(t, "The primary region of Acme Cloud is down for a day", *first.Description)
			assert.Equal(t, "Reviewed by Jane Doe", first.Note)

			second := result.ImportRisks.RiskEdges[1].Node
			assert.Equal(t, "Phishing of an administrator", second.Name)
			assert.Nil(t, second.Description)
			assert.NotEqual(t, first.ReferenceID, second.ReferenceID)

			assert.Equal(t, 2, countRisks(t, owner))
		},
	)

	t.Run(
		"dry run checks the rows and creates nothing",
		func(t *testing.T) {
			t.Parallel()

			owner := testutil.NewClient(t, testutil.RoleOwner)

			var result importRisksResult

			err := owner.Execute(
				importRisksMutation,
				map[string]any{
					"input": map[string]any{
						"organizationId": owner.GetOrganizationID().String(),
						"risks":          []map[string]any{{"name": "Cloud region outage", "category": "Availability"}},
						"dryRun":         true,
					},
				},
				&result,
			)
			require.NoError(t, err)

			assert.Empty(t, result.ImportRisks.Errors)
			assert.Empty(t, result.ImportRisks.RiskEdges)
			assert.Equal(t, 0, countRisks(t, owner))
		},
	)

	t.Run(
		"reports the errors of every row and creates nothing",
		func(t *testing.T) {
			t.Parallel()

			owner := testutil.NewClient(t, testutil.RoleOwner)

			var result importRisksResult

			err := owner.Execute(
				importRisksMutation,
				map[string]any{
					"input": map[string]any{
						"organizationId": owner.GetOrganizationID().String(),
						"risks": []map[string]any{
							{"name": "Cloud region outage", "category": "Availability"},
							{"name": "", "category": "Security"},
							{"name": "Vendor lock-in", "category": "", "description": "<script>alert(1)</script>"},
						},
					},
				},
				&result,
			)
			require.NoError(t, err)

			assert.Empty(t, result.ImportRisks.RiskEdges)
			require.Len(t, result.ImportRisks.Errors, 3)

			nameError := result.ImportRisks.Errors[0]
			assert.Equal(t, 2, nameError.Row)
			assert.Equal(t, "name", nameError.Field)
			assert.Equal(t, "REQUIRED", nameError.Code)
			assert.NotEmpty(t, nameError.Message)

			fields := map[string]string{}

			for _, rowError := range result.ImportRisks.Errors[1:] {
				assert.Equal(t, 3, rowError.Row)
				fields[rowError.Field] = rowError.Code
			}

			assert.Equal(t, map[string]string{"category": "REQUIRED", "description": "INVALID_FORMAT"}, fields)
			assert.Equal(t, 0, countRisks(t, owner))
		},
	)

	t.Run(
		"rejects more rows than one import takes",
		func(t *testing.T) {
			t.Parallel()

			owner := testutil.NewClient(t, testutil.RoleOwner)

			risks := make([]map[string]any, 0, 1001)
			for i := range 1001 {
				risks = append(risks, map[string]any{"name": fmt.Sprintf("Risk %d", i), "category": "Security"})
			}

			_, err := owner.Do(
				importRisksMutation,
				map[string]any{
					"input": map[string]any{
						"organizationId": owner.GetOrganizationID().String(),
						"risks":          risks,
					},
				},
			)
			require.Error(t, err)
			assert.Equal(t, 0, countRisks(t, owner))
		},
	)
}

func TestRisk_ImportAccess(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	viewer := testutil.NewClientInOrg(t, testutil.RoleViewer, owner)
	other := testutil.NewClient(t, testutil.RoleOwner)

	input := func(organizationID string) map[string]any {
		return map[string]any{
			"input": map[string]any{
				"organizationId": organizationID,
				"risks":          []map[string]any{{"name": "Cloud region outage", "category": "Availability"}},
			},
		}
	}

	t.Run(
		"a viewer cannot import",
		func(t *testing.T) {
			t.Parallel()

			err := viewer.ExecuteShouldFail(importRisksMutation, input(owner.GetOrganizationID().String()))
			testutil.RequireForbiddenError(t, err)
		},
	)

	t.Run(
		"an owner cannot import into another organization",
		func(t *testing.T) {
			t.Parallel()

			_, err := other.Do(importRisksMutation, input(owner.GetOrganizationID().String()))
			require.Error(t, err)
		},
	)

	t.Run(
		"nothing is created by the refused imports",
		func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, 0, countRisks(t, owner))
		},
	)
}
