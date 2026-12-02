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

import { addDays, addMonths, isMonth, monthWeeks, monthWindow } from "./calendarMonth";

describe("addDays", () => {
  it("crosses month and year boundaries", () => {
    expect(addDays("2026-12-30", 3)).toBe("2027-01-02");
    expect(addDays("2027-03-01", -1)).toBe("2027-02-28");
  });
});

describe("addMonths", () => {
  it("moves across years", () => {
    expect(addMonths("2026-12", 1)).toBe("2027-01");
    expect(addMonths("2027-01", -1)).toBe("2026-12");
  });
});

describe("isMonth", () => {
  it("accepts a year and a month only", () => {
    expect(isMonth("2026-12")).toBe(true);
    expect(isMonth("2026-13")).toBe(false);
    expect(isMonth("2026-12-01")).toBe(false);
    expect(isMonth("")).toBe(false);
  });
});

describe("monthWeeks", () => {
  it("starts on the Monday before the first day and covers the month", () => {
    const weeks = monthWeeks("2026-12");

    expect(weeks[0][0]).toBe("2026-11-30");
    expect(weeks[weeks.length - 1][6]).toBe("2027-01-03");
    expect(weeks).toHaveLength(5);
    for (const week of weeks) {
      expect(week).toHaveLength(7);
    }
  });

  it("adds no extra week when the month ends on a Sunday", () => {
    const weeks = monthWeeks("2026-05");

    expect(weeks[0][0]).toBe("2026-04-27");
    expect(weeks[weeks.length - 1][6]).toBe("2026-05-31");
  });
});

describe("monthWindow", () => {
  it("spans the grid from its first day to the day after its last", () => {
    expect(monthWindow("2026-12")).toEqual({
      from: "2026-11-30T00:00:00.000Z",
      to: "2027-01-04T00:00:00.000Z",
    });
  });
});
