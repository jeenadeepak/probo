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
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vektah/gqlparser/v2"
	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/validator/rules"
)

func loadConsoleSchema(t *testing.T) *ast.Schema {
	t.Helper()

	matches, err := filepath.Glob("../../../server/api/console/v1/graphql/*.graphql")
	require.NoError(t, err)
	require.NotEmpty(t, matches)

	sources := make([]*ast.Source, 0, len(matches))
	for _, match := range matches {
		input, err := os.ReadFile(match)
		require.NoError(t, err)

		sources = append(
			sources,
			&ast.Source{
				Name:  filepath.Base(match),
				Input: string(input),
			},
		)
	}

	schema, err := gqlparser.LoadSchema(sources...)
	require.NoError(t, err)

	return schema
}

func TestListQueries_MatchConsoleSchema(t *testing.T) {
	t.Parallel()

	schema := loadConsoleSchema(t)

	tests := []struct {
		name  string
		query string
	}{
		{
			name:  "by organization",
			query: listByOrgQuery,
		},
		{
			name:  "by risk",
			query: listByRiskQuery,
		},
		{
			name:  "by risk analysis",
			query: listByAnalysisQuery,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				_, errs := gqlparser.LoadQueryWithRules(schema, tt.query, rules.NewDefaultRules())
				assert.Empty(t, errs)
			},
		)
	}
}

func TestTreatmentPlan_TableAcceptance(t *testing.T) {
	t.Parallel()

	now := time.Date(2027, time.January, 15, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		payload string
		want    string
	}{
		{
			name:    "other treatment",
			payload: `{"treatment": "MITIGATED", "acceptance": null}`,
			want:    "-",
		},
		{
			name:    "accepted without sign-off",
			payload: `{"treatment": "ACCEPTED", "acceptance": null}`,
			want:    "not signed off",
		},
		{
			name:    "signed off without review date",
			payload: `{"treatment": "ACCEPTED", "acceptance": {"expiresAt": null}}`,
			want:    "signed off",
		},
		{
			name:    "signed off until a future review date",
			payload: `{"treatment": "ACCEPTED", "acceptance": {"expiresAt": "2027-06-30T00:00:00Z"}}`,
			want:    "until 2027-06-30",
		},
		{
			name:    "signed off with a review date today",
			payload: `{"treatment": "ACCEPTED", "acceptance": {"expiresAt": "2027-01-15T00:00:00Z"}}`,
			want:    "until 2027-01-15",
		},
		{
			name:    "signed off with a past review date",
			payload: `{"treatment": "ACCEPTED", "acceptance": {"expiresAt": "2027-01-01T00:00:00Z"}}`,
			want:    "expired 2027-01-01",
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				var p treatmentPlan
				require.NoError(t, json.Unmarshal([]byte(tt.payload), &p))
				assert.Equal(t, tt.want, p.tableAcceptance(now))
			},
		)
	}
}
