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

import { upcomingItemPath } from "./upcomingItemPath";

describe("upcomingItemPath", () => {
  it("links each record type to its page", () => {
    expect(upcomingItemPath("org", "Task", "task")).toBe("/organizations/org/governance/tasks/task");
    expect(upcomingItemPath("org", "InternalControl", "ic")).toBe("/organizations/org/governance/internal-controls/ic");
    expect(upcomingItemPath("org", "Obligation", "ob")).toBe("/organizations/org/registries/obligations/ob");
    expect(upcomingItemPath("org", "Finding", "fi")).toBe("/organizations/org/governance/findings/fi");
    expect(upcomingItemPath("org", "ProcessingActivity", "pa")).toBe("/organizations/org/privacy/processing-activities/pa");
    expect(upcomingItemPath("org", "AiSystem", "ai")).toBe("/organizations/org/registries/ai-systems/ai");
    expect(upcomingItemPath("org", "Document", "doc")).toBe("/organizations/org/governance/documents/doc");
  });

  it("encodes the identifiers", () => {
    expect(upcomingItemPath("o/g", "Task", "a b")).toBe("/organizations/o%2Fg/governance/tasks/a%20b");
  });

  it("has no page for an unknown record type", () => {
    expect(upcomingItemPath("org", "Risk", "risk")).toBeNull();
  });
});
