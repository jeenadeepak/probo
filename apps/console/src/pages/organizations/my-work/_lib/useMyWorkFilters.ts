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

import { todayAsDateInput } from "@probo/helpers";
import { useCallback, useMemo } from "react";
import { useSearchParams } from "react-router";

import { isMonth, monthOfDay, monthWindow } from "./calendarMonth";
import { isUpcomingItemType, type UpcomingItemType } from "./upcomingItemTypes";

export type MyWorkView = "list" | "month";

export interface MyWorkFilter {
  assigneeId: string | null;
  types: UpcomingItemType[] | null;
  from: string | null;
  to: string | null;
}

export function isMyWorkView(value: string): value is MyWorkView {
  return value === "list" || value === "month";
}

// The list view keeps the server's default window: everything overdue and
// the next 90 days. The month view asks for the days of its grid.
export function myWorkFilter(input: {
  view: MyWorkView;
  month: string;
  types: readonly UpcomingItemType[];
  assigneeId: string | null;
}): MyWorkFilter {
  const window = input.view === "month" ? monthWindow(input.month) : null;

  return {
    assigneeId: input.assigneeId,
    types: input.types.length > 0 ? [...input.types] : null,
    from: window?.from ?? null,
    to: window?.to ?? null,
  };
}

export function useMyWorkFilters() {
  const [searchParams, setSearchParams] = useSearchParams();
  const viewValue = searchParams.get("view") ?? "";
  const view: MyWorkView = isMyWorkView(viewValue) ? viewValue : "list";
  const monthValue = searchParams.get("month") ?? "";
  const month = isMonth(monthValue) ? monthValue : monthOfDay(todayAsDateInput());
  const typesKey = searchParams.getAll("type").filter(isUpcomingItemType).join(",");
  const assigneeId = searchParams.get("assignee") || null;

  const types = useMemo(
    () => (typesKey === "" ? [] : typesKey.split(",").filter(isUpcomingItemType)),
    [typesKey],
  );

  const filter = useMemo(
    () => myWorkFilter({ view, month, types, assigneeId }),
    [view, month, types, assigneeId],
  );

  const write = useCallback(
    (mutate: (next: URLSearchParams) => void) => {
      setSearchParams(
        (previous) => {
          const next = new URLSearchParams(previous);
          mutate(next);
          return next;
        },
        { replace: true },
      );
    },
    [setSearchParams],
  );

  const setView = useCallback((value: MyWorkView) => {
    write((next) => {
      if (value === "list") {
        next.delete("view");
      } else {
        next.set("view", value);
      }
    });
  }, [write]);

  const setMonth = useCallback((value: string) => {
    write((next) => {
      next.set("month", value);
    });
  }, [write]);

  const setTypes = useCallback((value: readonly UpcomingItemType[]) => {
    write((next) => {
      next.delete("type");
      for (const type of value) {
        next.append("type", type);
      }
    });
  }, [write]);

  const setAssigneeId = useCallback((value: string | null) => {
    write((next) => {
      if (value) {
        next.set("assignee", value);
      } else {
        next.delete("assignee");
      }
    });
  }, [write]);

  const clear = useCallback(() => {
    write((next) => {
      next.delete("type");
      next.delete("assignee");
    });
  }, [write]);

  return {
    view,
    month,
    types,
    assigneeId,
    filter,
    hasActiveFilters: types.length > 0 || assigneeId != null,
    setView,
    setMonth,
    setTypes,
    setAssigneeId,
    clear,
  };
}
