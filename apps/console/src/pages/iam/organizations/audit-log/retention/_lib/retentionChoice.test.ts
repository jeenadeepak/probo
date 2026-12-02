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

import { choiceFromRetention, requestFromChoice, sameRequest } from "./retentionChoice";

describe("choiceFromRetention", () => {
  it("keeps the mode for the server default and keep all", () => {
    expect(choiceFromRetention("SERVER_DEFAULT", null)).toEqual({ choice: "SERVER_DEFAULT", customDays: "" });
    expect(choiceFromRetention("KEEP_ALL", null)).toEqual({ choice: "KEEP_ALL", customDays: "" });
  });

  it("selects a preset period", () => {
    expect(choiceFromRetention("DELETE_AFTER", 1825)).toEqual({ choice: "1825", customDays: "" });
  });

  it("uses the custom choice for other periods", () => {
    expect(choiceFromRetention("DELETE_AFTER", 400)).toEqual({ choice: "CUSTOM", customDays: "400" });
  });
});

describe("requestFromChoice", () => {
  it("maps modes without a period", () => {
    expect(requestFromChoice("KEEP_ALL", "", 30, 3650)).toEqual({ mode: "KEEP_ALL", retentionDays: null });
  });

  it("maps a preset to a period", () => {
    expect(requestFromChoice("365", "", 30, 3650)).toEqual({ mode: "DELETE_AFTER", retentionDays: 365 });
  });

  it("reads custom days", () => {
    expect(requestFromChoice("CUSTOM", " 400 ", 30, 3650)).toEqual({ mode: "DELETE_AFTER", retentionDays: 400 });
  });

  it("refuses custom days out of range or not whole", () => {
    expect(requestFromChoice("CUSTOM", "29", 30, 3650)).toBeNull();
    expect(requestFromChoice("CUSTOM", "3651", 30, 3650)).toBeNull();
    expect(requestFromChoice("CUSTOM", "12.5", 30, 3650)).toBeNull();
    expect(requestFromChoice("CUSTOM", "", 30, 3650)).toBeNull();
  });

  it("refuses a preset above the server maximum", () => {
    expect(requestFromChoice("730", "", 30, 365)).toBeNull();
  });
});

describe("sameRequest", () => {
  it("compares mode and period", () => {
    expect(sameRequest({ mode: "DELETE_AFTER", retentionDays: 365 }, { mode: "DELETE_AFTER", retentionDays: 365 })).toBe(true);
    expect(sameRequest({ mode: "DELETE_AFTER", retentionDays: 365 }, { mode: "DELETE_AFTER", retentionDays: 730 })).toBe(false);
    expect(sameRequest(null, { mode: "KEEP_ALL", retentionDays: null })).toBe(false);
  });
});
