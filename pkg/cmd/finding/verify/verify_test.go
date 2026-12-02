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
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vektah/gqlparser/v2"
	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/validator/rules"
	"go.probo.inc/probo/pkg/cli/config"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
	"go.probo.inc/probo/pkg/cmd/iostreams"
)

func consoleSchema(t *testing.T) *ast.Schema {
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

func TestVerifyMutation_MatchesConsoleSchema(t *testing.T) {
	t.Parallel()

	_, errs := gqlparser.LoadQueryWithRules(consoleSchema(t), verifyMutation, rules.NewDefaultRules())
	require.Empty(t, errs)
}

func TestParseResult_AcceptsResultSpellings(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		value string
		want  string
	}{
		{name: "lowercase effective", value: "effective", want: "EFFECTIVE"},
		{name: "enum effective", value: "EFFECTIVE", want: "EFFECTIVE"},
		{name: "mixed case effective", value: "Effective", want: "EFFECTIVE"},
		{name: "hyphenated not effective", value: "not-effective", want: "NOT_EFFECTIVE"},
		{name: "underscored not effective", value: "not_effective", want: "NOT_EFFECTIVE"},
		{name: "enum not effective", value: "NOT_EFFECTIVE", want: "NOT_EFFECTIVE"},
		{name: "mixed case not effective", value: "Not-Effective", want: "NOT_EFFECTIVE"},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				got, err := parseResult(tt.value)
				require.NoError(t, err)
				assert.Equal(t, tt.want, got)
			},
		)
	}
}

func TestParseResult_RejectsOtherValues(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		value string
	}{
		{name: "empty", value: ""},
		{name: "antonym", value: "ineffective"},
		{name: "space separated", value: "not effective"},
		{name: "leading space", value: " effective"},
		{name: "trailing underscore", value: "effective_"},
		{name: "unrelated word", value: "yes"},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				got, err := parseResult(tt.value)
				require.Error(t, err)
				assert.ErrorContains(t, err, "invalid --result value")
				assert.Empty(t, got)
			},
		)
	}
}

func TestNewCmdVerify_RejectsInputBeforeRequest(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{
			name:    "missing notes",
			args:    []string{"finding-id", "--result", "effective"},
			wantErr: `required flag(s) "notes" not set`,
		},
		{
			name:    "missing result",
			args:    []string{"finding-id", "--notes", "Checked the Q3 review"},
			wantErr: `required flag(s) "result" not set`,
		},
		{
			name:    "unknown result",
			args:    []string{"finding-id", "--result", "partly", "--notes", "Checked the Q3 review"},
			wantErr: `invalid --result value "partly"`,
		},
		{
			name:    "empty notes",
			args:    []string{"finding-id", "--result", "effective", "--notes", ""},
			wantErr: "invalid --notes value",
		},
		{
			name:    "blank notes",
			args:    []string{"finding-id", "--result", "not-effective", "--notes", " \n\t"},
			wantErr: "invalid --notes value",
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				streams, _, _ := iostreams.Test()
				cmd := NewCmdVerify(
					&cmdutil.Factory{
						IOStreams: streams,
						Config: func() (*config.Config, error) {
							return nil, errors.New("config should not load")
						},
					},
				)
				cmd.SetOut(io.Discard)
				cmd.SetErr(io.Discard)
				cmd.SetArgs(tt.args)

				err := cmd.Execute()
				require.Error(t, err)
				assert.ErrorContains(t, err, tt.wantErr)
			},
		)
	}
}
