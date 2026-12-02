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
	"net/http"
	"net/http/httptest"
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

const updatedSettingsResponse = `{
	"data": {
		"updateDocumentApprovalSettings": {
			"documentApprovalSettings": {
				"blockSelfApproval": true,
				"requireApproval": false,
				"minimumApprovers": 2,
				"updatedAt": "2026-12-02T10:00:00Z"
			}
		}
	}
}`

func TestUpdateMutation_MatchesConsoleSchema(t *testing.T) {
	t.Parallel()

	matches, err := filepath.Glob("../../../../server/api/console/v1/graphql/*.graphql")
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

	_, errs := gqlparser.LoadQueryWithRules(schema, updateMutation, rules.NewDefaultRules())
	require.Empty(t, errs)
}

func TestNewCmdUpdate_RequiresAField(t *testing.T) {
	t.Parallel()

	streams, _, _ := iostreams.Test()
	factory := &cmdutil.Factory{
		IOStreams: streams,
		Config: func() (*config.Config, error) {
			return nil, fmt.Errorf("config should not load")
		},
	}

	cmd := NewCmdUpdate(factory)
	cmd.SetOut(streams.Out)
	cmd.SetErr(streams.ErrOut)
	cmd.SetArgs([]string{"--org", "org-id"})

	err := cmd.Execute()

	require.Error(t, err)
	assert.ErrorContains(t, err, "at least one field must be specified")
}

func TestNewCmdUpdate_SendsOnlyChangedFlags(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		args  []string
		input map[string]any
	}{
		{
			name: "block self-approval only",
			args: []string{"--block-self-approval"},
			input: map[string]any{
				"organizationId":    "org-id",
				"blockSelfApproval": true,
			},
		},
		{
			name: "require approval turned off",
			args: []string{"--require-approval=false"},
			input: map[string]any{
				"organizationId":  "org-id",
				"requireApproval": false,
			},
		},
		{
			name: "every rule",
			args: []string{
				"--block-self-approval=false",
				"--require-approval",
				"--minimum-approvers",
				"3",
			},
			input: map[string]any{
				"organizationId":    "org-id",
				"blockSelfApproval": false,
				"requireApproval":   true,
				"minimumApprovers":  float64(3),
			},
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				sent := make(chan map[string]any, 1)

				server := httptest.NewServer(
					http.HandlerFunc(
						func(w http.ResponseWriter, r *http.Request) {
							var body struct {
								Variables struct {
									Input map[string]any `json:"input"`
								} `json:"variables"`
							}

							if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
								w.WriteHeader(http.StatusBadRequest)

								return
							}

							sent <- body.Variables.Input

							w.Header().Set("Content-Type", "application/json")
							_, _ = w.Write([]byte(updatedSettingsResponse))
						},
					),
				)
				t.Cleanup(server.Close)

				streams, out, _ := iostreams.Test()
				factory := &cmdutil.Factory{
					IOStreams: streams,
					Config: func() (*config.Config, error) {
						return &config.Config{
							ActiveHost: server.URL,
							Hosts: map[string]*config.HostConfig{
								server.URL: {Token: "token"},
							},
						}, nil
					},
				}

				cmd := NewCmdUpdate(factory)
				cmd.SetOut(streams.Out)
				cmd.SetErr(streams.ErrOut)
				cmd.SetArgs(append([]string{"--org", "org-id", "--json"}, tt.args...))

				err := cmd.Execute()
				require.NoError(t, err)

				require.Len(t, sent, 1)
				assert.Equal(t, tt.input, <-sent)

				var printed approvalSettings
				require.NoError(t, json.Unmarshal(out.Bytes(), &printed))
				assert.True(t, printed.BlockSelfApproval)
				assert.Equal(t, 2, printed.MinimumApprovers)
			},
		)
	}
}
