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

export const approvalSettingsPage = tv({
  slots: {
    root: "flex flex-col gap-6",
    header: "flex flex-col gap-2",
  },
});

export const approvalSettingsPageSkeleton = tv({
  slots: {
    root: "flex flex-col gap-6",
    header: "flex flex-col gap-2",
    title: "w-32",
    description: "w-96 max-w-full",
    section: "flex flex-col gap-4",
    intro: "flex flex-col gap-1",
    sectionTitle: "w-40",
    sectionDescription: "w-80 max-w-full",
  },
});

export const approvalSettingsForm = tv({
  slots: {
    form: "flex flex-col gap-6",
    section: "flex flex-col gap-4",
    intro: "flex flex-col gap-1",
    toggle: "flex items-start gap-3",
    toggleCopy: "flex min-w-0 flex-col gap-1",
    // Stacks the two choices as full-width cards; the control lays them out
    // in a row otherwise.
    choices: "flex-col",
    indicator: "mt-0.5 shrink-0 self-start",
    choice: "flex min-w-0 flex-col gap-0.5",
    field: "flex flex-col gap-1",
    number: "w-24",
    actions: "flex justify-end gap-2",
  },
});
