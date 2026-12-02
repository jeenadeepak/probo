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

import { tv } from "tailwind-variants/lite";

export const upcomingItemColumnWidth = {
  type: "13rem",
  date: "12rem",
  status: "12rem",
} as const;

export const myWorkPage = tv({
  slots: {
    root: "flex flex-col gap-6",
    intro: "flex min-w-0 flex-col gap-1",
    toolbar: "flex flex-wrap items-center justify-between gap-2",
    filters: "flex flex-wrap items-center justify-end gap-2",
    filter: "w-48 shrink-0",
    section: "flex flex-col gap-4",
  },
  variants: {
    pending: {
      true: {
        section: "pointer-events-none opacity-50",
      },
    },
  },
});

export const upcomingItems = tv({
  slots: {
    root: "flex flex-col gap-6",
    group: "flex flex-col gap-2",
    groupTitle: "flex items-center gap-2",
    titleCell: "min-w-0 max-w-0 whitespace-normal [overflow-wrap:anywhere]",
    title: "line-clamp-2",
    date: "inline-flex items-center gap-1",
    empty: "flex flex-col items-center gap-3 rounded-4 border border-sand-6 px-6 py-12 text-center",
  },
});

export const upcomingItemCalendar = tv({
  slots: {
    root: "flex flex-col gap-3",
    header: "flex flex-wrap items-center justify-between gap-2",
    navigation: "flex items-center gap-1",
    grid: "w-full table-fixed border-collapse",
    caption: "sr-only",
    weekday: "border border-sand-6 bg-sand-2 px-2 py-1 text-left font-normal",
    day: "h-28 border border-sand-6 p-1 align-top",
    dayNumber: "mb-1 flex size-6 items-center justify-center rounded-full",
    items: "flex flex-col gap-1",
    item: "flex min-w-0 flex-col gap-0.5 rounded-2 bg-sand-3 px-1.5 py-1",
    itemLink: "min-w-0 max-w-full",
    itemTitle: "min-w-0 truncate",
  },
  variants: {
    outside: {
      true: {
        day: "bg-sand-2",
      },
    },
    today: {
      true: {
        dayNumber: "bg-indigo-4",
      },
    },
  },
});
