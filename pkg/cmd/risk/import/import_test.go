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

package riskimport_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	riskimport "go.probo.inc/probo/pkg/cmd/risk/import"
)

func TestReadCSV(t *testing.T) {
	t.Parallel()

	t.Run(
		"numbers rows as in a spreadsheet and skips empty rows",
		func(t *testing.T) {
			t.Parallel()

			records, err := riskimport.ReadCSV(
				[]byte("\uFEFFName , Category\n" +
					"Cloud region outage,\" Availability \"\n" +
					",\n" +
					"\"Phishing, of an administrator\",Security\n"),
			)
			require.NoError(t, err)
			require.Len(t, records, 2)

			assert.Equal(t, 2, records[0].Row)
			assert.Equal(t, map[string]string{"Name": "Cloud region outage", "Category": "Availability"}, records[0].Values)
			assert.Equal(t, 4, records[1].Row)
			assert.Equal(t, "Phishing, of an administrator", records[1].Values["Name"])
		},
	)

	t.Run(
		"reads an empty file",
		func(t *testing.T) {
			t.Parallel()

			records, err := riskimport.ReadCSV(nil)
			require.NoError(t, err)
			assert.Empty(t, records)
		},
	)
}

func TestReadJSON(t *testing.T) {
	t.Parallel()

	t.Run(
		"reads scalar values",
		func(t *testing.T) {
			t.Parallel()

			records, err := riskimport.ReadJSON([]byte(`[{"name": " Vendor lock-in ", "category": "Third party", "note": null, "score": 4}]`))
			require.NoError(t, err)
			require.Len(t, records, 1)

			assert.Equal(t, 1, records[0].Row)
			assert.Equal(
				t,
				map[string]string{"name": "Vendor lock-in", "category": "Third party", "note": "", "score": "4"},
				records[0].Values,
			)
		},
	)

	t.Run(
		"rejects nested values",
		func(t *testing.T) {
			t.Parallel()

			_, err := riskimport.ReadJSON([]byte(`[{"name": {"en": "Vendor lock-in"}}]`))
			require.Error(t, err)
		},
	)

	t.Run(
		"rejects a document that is not an array",
		func(t *testing.T) {
			t.Parallel()

			_, err := riskimport.ReadJSON([]byte(`{"name": "Vendor lock-in"}`))
			require.Error(t, err)
		},
	)
}

func TestParseColumns(t *testing.T) {
	t.Parallel()

	columns, err := riskimport.ParseColumns([]string{"Name=Risk title", " description = Details "})
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"name": "Risk title", "description": "Details"}, columns)

	_, err = riskimport.ParseColumns([]string{"owner=Owner"})
	require.Error(t, err)

	_, err = riskimport.ParseColumns([]string{"name"})
	require.Error(t, err)
}

func TestBuildRisks(t *testing.T) {
	t.Parallel()

	records := []riskimport.Record{
		{Row: 2, Values: map[string]string{"Risk title": "Cloud region outage", "CATEGORY": "Availability", "Details": "Acme Cloud is down", "Note": ""}},
		{Row: 3, Values: map[string]string{"Risk title": "Vendor lock-in", "CATEGORY": "", "Details": "", "Note": "Reviewed by Jane Doe"}},
	}

	t.Run(
		"reads mapped columns and columns named like the fields",
		func(t *testing.T) {
			t.Parallel()

			risks, err := riskimport.BuildRisks(records, map[string]string{"name": "risk title", "description": "Details"})
			require.NoError(t, err)
			assert.Equal(
				t,
				[]map[string]any{
					{"name": "Cloud region outage", "category": "Availability", "description": "Acme Cloud is down"},
					{"name": "Vendor lock-in", "category": "", "note": "Reviewed by Jane Doe"},
				},
				risks,
			)
		},
	)

	t.Run(
		"requires a name and a category column",
		func(t *testing.T) {
			t.Parallel()

			_, err := riskimport.BuildRisks(records, nil)
			require.ErrorContains(t, err, "no name column")
		},
	)

	t.Run(
		"rejects a mapped column that is not in the file",
		func(t *testing.T) {
			t.Parallel()

			_, err := riskimport.BuildRisks(records, map[string]string{"name": "Title"})
			require.ErrorContains(t, err, `column "Title"`)
		},
	)
}
