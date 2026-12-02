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

import { toDateInput } from "@probo/helpers";

import { addDays } from "./calendarMonth";
import { isWaitingForDecision } from "./upcomingItemTypes";

export const upcomingItemGroups = [
  "overdue",
  "waiting",
  "nextSevenDays",
  "later",
] as const;

export type UpcomingItemGroup = (typeof upcomingItemGroups)[number];

// today is the "YYYY-MM-DD" day the list is read on.
export function upcomingItemGroup(type: string, date: string, today: string): UpcomingItemGroup {
  if (isWaitingForDecision(type)) {
    return "waiting";
  }

  const day = toDateInput(date);
  if (day < today) {
    return "overdue";
  }

  if (day < addDays(today, 7)) {
    return "nextSevenDays";
  }

  return "later";
}

// Splits items into groups, keeping the order the API returned within each
// group.
export function groupUpcomingItems<T>(
  items: readonly T[],
  groupOf: (item: T) => UpcomingItemGroup,
): Record<UpcomingItemGroup, T[]> {
  const groups: Record<UpcomingItemGroup, T[]> = {
    overdue: [],
    waiting: [],
    nextSevenDays: [],
    later: [],
  };

  for (const item of items) {
    groups[groupOf(item)].push(item);
  }

  return groups;
}
