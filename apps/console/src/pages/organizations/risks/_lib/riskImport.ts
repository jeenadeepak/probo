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

export const importFields = ["name", "category", "description", "note"] as const;

export type ImportField = (typeof importFields)[number];

export const requiredImportFields: readonly ImportField[] = ["name", "category"];

// The server takes at most this many rows in one import.
export const maxImportRows = 1000;

export type ImportSheet = {
  headers: string[];
  rows: { row: number; values: string[] }[];
};

// The index of the column each field is read from, or null.
export type ColumnMapping = Record<ImportField, number | null>;

export type ImportRiskRow = {
  name: string;
  category: string;
  description?: string;
  note?: string;
};

const headerAliases: Record<ImportField, string[]> = {
  name: ["name", "risk", "risk name", "title", "risk title"],
  category: ["category", "risk category", "type"],
  description: ["description", "details", "risk description"],
  note: ["note", "notes", "comment", "comments"],
};

// readSheet splits the cells of a CSV file into its header and its rows,
// numbered as in a spreadsheet: the header is row 1. Rows without any value
// are left out.
export function readSheet(cells: string[][]): ImportSheet {
  const [header = [], ...lines] = cells;
  const headers = header.map((name, index) =>
    (index === 0 ? name.replace(/^\uFEFF/, "") : name).trim(),
  );

  const rows = lines.flatMap((values, index) => {
    const trimmed = values.map(value => value.trim());

    return trimmed.some(value => value !== "")
      ? [{ row: index + 2, values: trimmed }]
      : [];
  });

  return { headers, rows };
}

// guessColumnMapping reads each field from the first unused column whose
// header is a usual name for it, in any case.
export function guessColumnMapping(headers: string[]): ColumnMapping {
  const normalized = headers.map(header => header.toLowerCase());
  const used = new Set<number>();
  const mapping = {} as ColumnMapping;

  for (const field of importFields) {
    const index = normalized.findIndex(
      (header, i) => !used.has(i) && headerAliases[field].includes(header),
    );

    mapping[field] = index === -1 ? null : index;

    if (index !== -1) {
      used.add(index);
    }
  }

  return mapping;
}

export function buildImportRows(
  sheet: ImportSheet,
  mapping: ColumnMapping,
): ImportRiskRow[] {
  return sheet.rows.map(({ values }) => {
    const valueOf = (field: ImportField) => {
      const index = mapping[field];

      return index === null ? "" : (values[index] ?? "");
    };

    const row: ImportRiskRow = {
      name: valueOf("name"),
      category: valueOf("category"),
    };

    const description = valueOf("description");
    if (description !== "") {
      row.description = description;
    }

    const note = valueOf("note");
    if (note !== "") {
      row.note = note;
    }

    return row;
  });
}
