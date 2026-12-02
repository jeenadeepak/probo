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

export const auditLogRetentionPage = tv({
  slots: {
    root: "flex max-w-3xl flex-col gap-6",
    back: "self-start",
    intro: "flex min-w-0 flex-col gap-2",
  },
});

export const auditLogRetentionPageSkeleton = tv({
  slots: {
    root: "flex max-w-3xl flex-col gap-6",
    back: "w-24",
    intro: "flex min-w-0 flex-col gap-2",
    title: "w-48",
    description: "w-96 max-w-full",
    card: "flex flex-col gap-4",
    field: "w-72 max-w-full",
    line: "w-80 max-w-full",
    action: "w-24",
  },
});

export const auditLogRetentionForm = tv({
  slots: {
    root: "flex flex-col gap-5",
    heading: "flex flex-col gap-1",
    fields: "flex flex-wrap items-end gap-3",
    choice: "w-80 max-w-full",
    days: "w-32",
    facts: "flex flex-col gap-1",
    footer: "flex flex-wrap items-center justify-between gap-3",
  },
});
