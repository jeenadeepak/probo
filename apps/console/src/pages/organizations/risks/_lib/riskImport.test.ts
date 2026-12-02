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

import { describe, expect, it } from "vitest";

import { buildImportRows, guessColumnMapping, readSheet } from "./riskImport";

describe("readSheet", () => {
  it("numbers rows as in a spreadsheet and skips empty rows", () => {
    expect(
      readSheet([
        ["\uFEFFRisk title ", "Category"],
        ["Cloud region outage", " Availability "],
        ["", " "],
        ["Phishing", "Security"],
      ]),
    ).toEqual({
      headers: ["Risk title", "Category"],
      rows: [
        { row: 2, values: ["Cloud region outage", "Availability"] },
        { row: 4, values: ["Phishing", "Security"] },
      ],
    });
  });

  it("reads an empty file", () => {
    expect(readSheet([])).toEqual({ headers: [], rows: [] });
  });
});

describe("guessColumnMapping", () => {
  it("matches usual header names in any case", () => {
    expect(guessColumnMapping(["ID", "Risk Title", "Type", "Details", "Comments"])).toEqual({
      name: 1,
      category: 2,
      description: 3,
      note: 4,
    });
  });

  it("leaves a field unmapped when no header matches", () => {
    expect(guessColumnMapping(["Name", "Owner"])).toEqual({
      name: 0,
      category: null,
      description: null,
      note: null,
    });
  });
});

describe("buildImportRows", () => {
  it("reads each field from its column and leaves empty optional fields out", () => {
    const sheet = readSheet([
      ["Name", "Category", "Description"],
      ["Cloud region outage", "Availability", "Acme Cloud is down"],
      ["Vendor lock-in", "", ""],
    ]);

    expect(
      buildImportRows(sheet, { name: 0, category: 1, description: 2, note: null }),
    ).toEqual([
      { name: "Cloud region outage", category: "Availability", description: "Acme Cloud is down" },
      { name: "Vendor lock-in", category: "" },
    ]);
  });
});
