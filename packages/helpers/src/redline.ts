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

export type RedlineEntry =
    | { type: "block"; index: number }
    | { type: "fold"; start: number; end: number };

/**
 * Lists the blocks of a document comparison to show. Unchanged blocks more
 * than `context` blocks away from a change fold together; a fold covers the
 * blocks from `start` up to `end` (excluded). Folds whose start is in
 * `expanded` show their blocks, and a single unchanged block never folds.
 */
export function foldUnchangedBlocks(
    changes: readonly string[],
    context: number,
    expanded: ReadonlySet<number> = new Set(),
): RedlineEntry[] {
    const shown = changes.map(() => false);

    changes.forEach((change, index) => {
        if (change === "UNCHANGED") {
            return;
        }

        const first = Math.max(0, index - context);
        const last = Math.min(changes.length - 1, index + context);
        for (let i = first; i <= last; i++) {
            shown[i] = true;
        }
    });

    const entries: RedlineEntry[] = [];
    let index = 0;

    while (index < changes.length) {
        if (shown[index]) {
            entries.push({ type: "block", index });
            index++;
            continue;
        }

        const start = index;
        while (index < changes.length && !shown[index]) {
            index++;
        }

        if (index - start < 2 || expanded.has(start)) {
            for (let i = start; i < index; i++) {
                entries.push({ type: "block", index: i });
            }
            continue;
        }

        entries.push({ type: "fold", start, end: index });
    }

    return entries;
}
