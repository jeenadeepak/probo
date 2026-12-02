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

// Package riskimport implements `prb risk import`.
package riskimport

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

const importMutation = `
mutation RiskImport($input: ImportRisksInput!) {
  importRisks(input: $input) {
    riskEdges {
      node {
        id
        referenceId
        name
        category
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

// Fields lists the risk fields an import reads.
var Fields = []string{"name", "category", "description", "note"}

type (
	importedRisk struct {
		ID          string `json:"id"`
		ReferenceID string `json:"referenceId"`
		Name        string `json:"name"`
		Category    string `json:"category"`
	}

	rowError struct {
		Row     int    `json:"row"`
		Field   string `json:"field"`
		Code    string `json:"code"`
		Message string `json:"message"`
	}

	importResponse struct {
		ImportRisks struct {
			RiskEdges []struct {
				Node importedRisk `json:"node"`
			} `json:"riskEdges"`
			Errors []rowError `json:"errors"`
		} `json:"importRisks"`
	}

	importResult struct {
		DryRun bool           `json:"dryRun"`
		Risks  []importedRisk `json:"risks"`
		Errors []rowError     `json:"errors"`
	}

	// Record is one row of the file: its values by column name, and the
	// row number to show for it.
	Record struct {
		Row    int
		Values map[string]string
	}
)

func NewCmdImport(f *cmdutil.Factory) *cobra.Command {
	var (
		flagOrg     string
		flagFile    string
		flagColumns []string
		flagDryRun  bool
		flagOutput  *string
	)

	cmd := &cobra.Command{
		Use:   "import",
		Short: "Import risks from a CSV or JSON file",
		Long: `Import risks from a CSV file with a header row, or from a JSON array of
objects (a file ending in .json). Each row becomes a risk with a name, a
category, and optionally a description and a note.

Columns named like the fields (name, category, description, note, in any
case) are read without options. Use --column to read a field from another
column. Every row is checked first: when a row is invalid, nothing is
imported and the errors are listed with their row number, counting the
CSV header as row 1.`,
		Example: `  # Check a register without importing it
  prb risk import --file risks.csv --dry-run

  # Import a register whose columns have other names
  prb risk import --file risks.csv --column name="Risk title" --column description=Details`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cmdutil.ValidateOutputFlag(flagOutput); err != nil {
				return err
			}

			if flagFile == "" {
				return fmt.Errorf("file is required; pass --file")
			}

			columns, err := ParseColumns(flagColumns)
			if err != nil {
				return err
			}

			records, err := ReadFile(flagFile)
			if err != nil {
				return err
			}

			if len(records) == 0 {
				return fmt.Errorf("%s has no rows to import", flagFile)
			}

			risks, err := BuildRisks(records, columns)
			if err != nil {
				return err
			}

			client, hc, err := f.GraphQLClient(cmdutil.ConsoleEndpoint)
			if err != nil {
				return err
			}

			flagOrg, err = cmdutil.ResolveOrganization(flagOrg, hc.Organization)
			if err != nil {
				return err
			}

			data, err := client.Do(
				importMutation,
				map[string]any{
					"input": map[string]any{
						"organizationId": flagOrg,
						"risks":          risks,
						"dryRun":         flagDryRun,
					},
				},
			)
			if err != nil {
				return err
			}

			var resp importResponse
			if err := json.Unmarshal(data, &resp); err != nil {
				return fmt.Errorf("cannot parse response: %w", err)
			}

			result := importResult{
				DryRun: flagDryRun,
				Risks:  make([]importedRisk, 0, len(resp.ImportRisks.RiskEdges)),
				Errors: make([]rowError, 0, len(resp.ImportRisks.Errors)),
			}

			for _, edge := range resp.ImportRisks.RiskEdges {
				result.Risks = append(result.Risks, edge.Node)
			}

			for _, rowErr := range resp.ImportRisks.Errors {
				if rowErr.Row >= 1 && rowErr.Row <= len(records) {
					rowErr.Row = records[rowErr.Row-1].Row
				}

				result.Errors = append(result.Errors, rowErr)
			}

			return printResult(f, *flagOutput, result, len(records))
		},
	}

	cmdutil.AddOrganizationFlag(cmd, &flagOrg, "Organization ID")
	cmd.Flags().StringVar(&flagFile, "file", "", "CSV or JSON file to import (required)")
	cmd.Flags().StringArrayVar(&flagColumns, "column", nil, "Read a field from a column: <field>=<column> (repeatable)")
	cmd.Flags().BoolVar(&flagDryRun, "dry-run", false, "Check every row without importing")

	flagOutput = cmdutil.AddOutputFlag(cmd)

	return cmd
}

func printResult(f *cmdutil.Factory, output string, result importResult, total int) error {
	invalidRows := map[int]struct{}{}
	for _, rowErr := range result.Errors {
		invalidRows[rowErr.Row] = struct{}{}
	}

	var failure error
	if len(result.Errors) > 0 {
		failure = fmt.Errorf("%d of %d rows are invalid; no risk was imported", len(invalidRows), total)
	}

	if output == cmdutil.OutputJSON {
		if err := cmdutil.PrintJSON(f.IOStreams.Out, result); err != nil {
			return err
		}

		return failure
	}

	out := f.IOStreams.Out

	switch {
	case failure != nil:
		rows := make([][]string, 0, len(result.Errors))
		for _, rowErr := range result.Errors {
			rows = append(rows, []string{strconv.Itoa(rowErr.Row), rowErr.Field, rowErr.Message})
		}

		_, _ = fmt.Fprintln(out, cmdutil.NewTable("ROW", "FIELD", "ERROR").Rows(rows...))

		return failure
	case result.DryRun:
		_, _ = fmt.Fprintf(out, "%s valid; nothing was imported (dry run)\n", countRisks(total, "is", "are"))
	default:
		rows := make([][]string, 0, len(result.Risks))
		for _, risk := range result.Risks {
			rows = append(rows, []string{risk.ReferenceID, risk.ID, risk.Name, risk.Category})
		}

		_, _ = fmt.Fprintln(out, cmdutil.NewTable("REFERENCE", "ID", "NAME", "CATEGORY").Rows(rows...))
		_, _ = fmt.Fprintf(f.IOStreams.ErrOut, "Imported %s\n", countRisks(len(result.Risks), "", ""))
	}

	return nil
}

// countRisks writes n risks, followed by the verb that agrees with n.
func countRisks(n int, singular string, plural string) string {
	text := fmt.Sprintf("%d risks %s", n, plural)
	if n == 1 {
		text = "1 risk " + singular
	}

	return strings.TrimSpace(text)
}

// ParseColumns reads --column values of the form <field>=<column>.
func ParseColumns(values []string) (map[string]string, error) {
	columns := make(map[string]string, len(values))

	for _, value := range values {
		field, column, ok := strings.Cut(value, "=")
		field = strings.ToLower(strings.TrimSpace(field))
		column = strings.TrimSpace(column)

		if !ok || column == "" {
			return nil, fmt.Errorf("invalid --column %q; use <field>=<column>", value)
		}

		if !slices.Contains(Fields, field) {
			return nil, fmt.Errorf("invalid --column %q; the field must be one of %s", value, strings.Join(Fields, ", "))
		}

		columns[field] = column
	}

	return columns, nil
}

// ReadFile reads the records of a JSON file (.json) or of a CSV file.
func ReadFile(path string) ([]Record, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read %s: %w", path, err)
	}

	if strings.EqualFold(filepath.Ext(path), ".json") {
		return ReadJSON(data)
	}

	return ReadCSV(data)
}

// ReadCSV reads a CSV file with a header row. Rows count from 2, as in a
// spreadsheet. Rows where every value is empty are skipped.
func ReadCSV(data []byte) ([]Record, error) {
	reader := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(data, []byte("\uFEFF"))))
	reader.FieldsPerRecord = -1

	header, err := reader.Read()
	if errors.Is(err, io.EOF) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("cannot read CSV header: %w", err)
	}

	for i, name := range header {
		header[i] = strings.TrimSpace(name)
	}

	var records []Record

	for row := 2; ; row++ {
		values, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			return nil, fmt.Errorf("cannot read CSV row %d: %w", row, err)
		}

		record := Record{Row: row, Values: make(map[string]string, len(header))}
		empty := true

		for i, value := range values {
			if i >= len(header) {
				break
			}

			value = strings.TrimSpace(value)
			if value != "" {
				empty = false
			}

			record.Values[header[i]] = value
		}

		if !empty {
			records = append(records, record)
		}
	}

	return records, nil
}

// ReadJSON reads a JSON array of objects whose values are strings, numbers,
// booleans or null. Rows count from 1.
func ReadJSON(data []byte) ([]Record, error) {
	var objects []map[string]any
	if err := json.Unmarshal(data, &objects); err != nil {
		return nil, fmt.Errorf("cannot read JSON: expected an array of objects: %w", err)
	}

	records := make([]Record, 0, len(objects))

	for i, object := range objects {
		record := Record{Row: i + 1, Values: make(map[string]string, len(object))}

		for key, value := range object {
			switch v := value.(type) {
			case nil:
				record.Values[key] = ""
			case string:
				record.Values[key] = strings.TrimSpace(v)
			case float64, bool:
				record.Values[key] = fmt.Sprint(v)
			default:
				return nil, fmt.Errorf("cannot read JSON row %d: %q must be a string, a number or a boolean", i+1, key)
			}
		}

		records = append(records, record)
	}

	return records, nil
}

// BuildRisks maps the records to the risks of the import. A field is read
// from the column that columns names for it, or else from the column named
// like the field in any case.
func BuildRisks(records []Record, columns map[string]string) ([]map[string]any, error) {
	available := map[string]string{}

	for _, record := range records {
		for name := range record.Values {
			if _, ok := available[strings.ToLower(name)]; !ok {
				available[strings.ToLower(name)] = name
			}
		}
	}

	resolved := make(map[string]string, len(Fields))

	for _, field := range Fields {
		column, mapped := columns[field]
		if !mapped {
			column = field
		}

		name, ok := available[strings.ToLower(column)]

		switch {
		case ok:
			resolved[field] = name
		case mapped:
			return nil, fmt.Errorf("column %q of --column %s is not in the file", column, field)
		case field == "name" || field == "category":
			return nil, fmt.Errorf("no %s column; add one or pass --column %s=<column>", field, field)
		}
	}

	risks := make([]map[string]any, 0, len(records))

	for _, record := range records {
		risk := map[string]any{
			"name":     record.Values[resolved["name"]],
			"category": record.Values[resolved["category"]],
		}

		for _, field := range []string{"description", "note"} {
			column, ok := resolved[field]
			if !ok {
				continue
			}

			if value := record.Values[column]; value != "" {
				risk[field] = value
			}
		}

		risks = append(risks, risk)
	}

	return risks, nil
}
