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

// Redline of a document: its blocks in reading order, each marked inserted,
// deleted, changed or unchanged, with inline insertions and deletions.
// Unchanged blocks are dimmed so the changes stand out.
export const redline = tv({
  slots: {
    root: "flex min-w-0 flex-col gap-1",
    block: [
      "min-w-0 whitespace-pre-wrap break-words rounded-2 border-l-2 py-1 pr-2 pl-3",
      "text-3 text-sand-12",
    ],
    insertion: "rounded-1 bg-green-3 text-green-11 underline decoration-green-9 underline-offset-2",
    deletion: "rounded-1 bg-red-3 text-red-11 line-through decoration-red-9",
  },
  variants: {
    change: {
      unchanged: { block: "border-transparent text-sand-11 opacity-70" },
      inserted: { block: "border-green-9 bg-green-2" },
      deleted: { block: "border-red-9 bg-red-2" },
      changed: { block: "border-amber-9 bg-amber-2" },
    },
    kind: {
      paragraph: {},
      heading: { block: "text-4 font-medium" },
      listItem: { block: "before:mr-2 before:content-['•']" },
      code: { block: "font-mono text-2" },
      quote: { block: "italic" },
    },
  },
  defaultVariants: {
    change: "unchanged",
    kind: "paragraph",
  },
});
