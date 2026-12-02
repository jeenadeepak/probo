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
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCLI_RiskImport(t *testing.T) {
	t.Parallel()

	session := newPRBSession(t)
	dir := t.TempDir()

	register := filepath.Join(dir, "register.csv")
	require.NoError(
		t,
		os.WriteFile(
			register,
			[]byte("Risk title,Category,Details\n"+
				"Cloud region outage,Availability,\"Acme Cloud is down, for a day\"\n"+
				",,\n"+
				"Phishing of an administrator,Security,\n"),
			0o600,
		),
	)

	stdout := session.must(
		"risk", "import",
		"--org", session.orgID,
		"--file", register,
		"--column", "name=Risk title",
		"--column", "description=Details",
		"--dry-run",
	)
	assert.Contains(t, stdout, "2 risks are valid; nothing was imported (dry run)")
	assert.Contains(t, session.must("risk", "list", "--org", session.orgID), "No risks found.")

	invalid := filepath.Join(dir, "invalid.csv")
	require.NoError(
		t,
		os.WriteFile(invalid, []byte("name,category\nCloud region outage,Availability\nVendor lock-in,\n"), 0o600),
	)

	stdout, stderr, err := session.run("risk", "import", "--org", session.orgID, "--file", invalid)
	require.Error(t, err)
	assert.Contains(t, stdout, "category")
	assert.Contains(t, stderr, "1 of 2 rows are invalid; no risk was imported")

	_, stderr, err = session.run("risk", "import", "--org", session.orgID, "--file", register)
	require.Error(t, err)
	assert.Contains(t, stderr, "no name column")

	stdout = session.must(
		"risk", "import",
		"--org", session.orgID,
		"--file", register,
		"--column", "name=risk title",
		"--column", "description=Details",
		"--json",
	)

	var result struct {
		DryRun bool `json:"dryRun"`
		Risks  []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"risks"`
		Errors []json.RawMessage `json:"errors"`
	}
	require.NoError(t, json.Unmarshal([]byte(stdout), &result), "stdout:\n%s", stdout)
	assert.False(t, result.DryRun)
	assert.Empty(t, result.Errors)
	require.Len(t, result.Risks, 2)
	assert.Equal(t, "Cloud region outage", result.Risks[0].Name)

	listed := session.must("risk", "list", "--org", session.orgID, "--json")
	assert.Contains(t, listed, result.Risks[0].ID)
	assert.Contains(t, listed, result.Risks[1].ID)

	assert.Contains(t, session.must("risk", "view", result.Risks[0].ID, "--json"), "Acme Cloud is down, for a day")

	jsonRegister := filepath.Join(dir, "register.json")
	require.NoError(
		t,
		os.WriteFile(jsonRegister, []byte(`[{"Name": "Supplier insolvency", "Category": "Third party", "Note": null}]`), 0o600),
	)
	assert.Contains(
		t,
		session.must("risk", "import", "--org", session.orgID, "--file", jsonRegister, "--dry-run"),
		"1 risk is valid; nothing was imported (dry run)",
	)
}
