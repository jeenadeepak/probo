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

import { publishErrorDescription } from "./publishErrorDescription";

describe("publishErrorDescription", () => {
  it("writes an approval rule refusal as a sentence", () => {
    expect(publishErrorDescription(new Error("approval is required: publish with approvers")))
      .toBe("Approval is required: publish with approvers.");
    expect(publishErrorDescription(new Error("at least 2 approvers are required")))
      .toBe("At least 2 approvers are required.");
  });

  it("keeps a message that already ends a sentence", () => {
    expect(publishErrorDescription(new Error("An internal server error occurred. Please try again later.")))
      .toBe("An internal server error occurred. Please try again later.");
  });

  it("has nothing to say without a message", () => {
    expect(publishErrorDescription(new Error(""))).toBeUndefined();
    expect(publishErrorDescription(new Error("  "))).toBeUndefined();
    expect(publishErrorDescription("approval is required")).toBeUndefined();
    expect(publishErrorDescription(null)).toBeUndefined();
  });
});
