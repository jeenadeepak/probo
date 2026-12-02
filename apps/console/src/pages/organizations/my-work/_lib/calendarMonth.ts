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

// Days are "YYYY-MM-DD" strings and months "YYYY-MM" strings. A due date is
// stored as midnight UTC, so an item falls on the UTC day of its date, the
// same day the rest of the console shows for due dates.

const monthPattern = /^\d{4}-(0[1-9]|1[0-2])$/;

function parseDay(day: string): Date {
  const [year, month, date] = day.split("-").map(Number);
  return new Date(Date.UTC(year, month - 1, date));
}

function formatDay(value: Date): string {
  return value.toISOString().slice(0, 10);
}

export function isMonth(value: string): boolean {
  return monthPattern.test(value);
}

export function monthOfDay(day: string): string {
  return day.slice(0, 7);
}

export function addDays(day: string, count: number): string {
  const value = parseDay(day);
  value.setUTCDate(value.getUTCDate() + count);
  return formatDay(value);
}

export function addMonths(month: string, count: number): string {
  const value = parseDay(`${month}-01`);
  value.setUTCMonth(value.getUTCMonth() + count);
  return formatDay(value).slice(0, 7);
}

// Weeks of the month grid, Monday first. Days before the 1st and after the
// last day of the month fill the first and last weeks.
export function monthWeeks(month: string): string[][] {
  const first = parseDay(`${month}-01`);
  const mondayOffset = (first.getUTCDay() + 6) % 7;
  let day = addDays(`${month}-01`, -mondayOffset);
  const weeks: string[][] = [];

  do {
    const week: string[] = [];
    for (let index = 0; index < 7; index++) {
      week.push(day);
      day = addDays(day, 1);
    }
    weeks.push(week);
  } while (monthOfDay(day) === month);

  return weeks;
}

// The query window covering the whole grid: from its first day to the day
// after its last day, as UTC instants.
export function monthWindow(month: string): { from: string; to: string } {
  const weeks = monthWeeks(month);
  const first = weeks[0][0];
  const last = weeks[weeks.length - 1][6];

  return {
    from: `${first}T00:00:00.000Z`,
    to: `${addDays(last, 1)}T00:00:00.000Z`,
  };
}
