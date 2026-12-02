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

import { groupUpcomingItems, upcomingItemGroup } from "./upcomingItemGroups";

describe("upcomingItemGroup", () => {
  const today = "2026-12-02";

  it("puts requests waiting for a decision apart whatever their date", () => {
    expect(upcomingItemGroup("DOCUMENT_APPROVAL", "2026-10-01T09:00:00Z", today)).toBe("waiting");
    expect(upcomingItemGroup("DOCUMENT_SIGNATURE", "2026-12-02T09:00:00Z", today)).toBe("waiting");
  });

  it("splits dated items by their day", () => {
    expect(upcomingItemGroup("TASK_DEADLINE", "2026-12-01T00:00:00Z", today)).toBe("overdue");
    expect(upcomingItemGroup("FINDING_DUE", "2026-12-02T00:00:00Z", today)).toBe("nextSevenDays");
    expect(upcomingItemGroup("FINDING_DUE", "2026-12-08T23:00:00Z", today)).toBe("nextSevenDays");
    expect(upcomingItemGroup("OBLIGATION_DUE", "2026-12-09T00:00:00Z", today)).toBe("later");
  });
});

describe("groupUpcomingItems", () => {
  it("keeps the order of the items within each group", () => {
    const groups = groupUpcomingItems(
      [
        { type: "TASK_DEADLINE", date: "2026-11-20T00:00:00Z", id: "a" },
        { type: "DOCUMENT_APPROVAL", date: "2026-11-21T00:00:00Z", id: "b" },
        { type: "TASK_DEADLINE", date: "2026-11-25T00:00:00Z", id: "c" },
        { type: "AI_SYSTEM_REVIEW", date: "2027-01-15T00:00:00Z", id: "d" },
      ],
      item => upcomingItemGroup(item.type, item.date, "2026-12-02"),
    );

    expect(groups.overdue.map(item => item.id)).toEqual(["a", "c"]);
    expect(groups.waiting.map(item => item.id)).toEqual(["b"]);
    expect(groups.nextSevenDays).toEqual([]);
    expect(groups.later.map(item => item.id)).toEqual(["d"]);
  });
});
