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

import { foldUnchangedBlocks } from "./redline";

const U = "UNCHANGED";
const I = "INSERTED";
const D = "DELETED";
const C = "CHANGED";

describe("foldUnchangedBlocks", () => {
    it("keeps context around changes and folds the rest", () => {
        expect(foldUnchangedBlocks([U, U, U, C, U, U, U, U, I, U, U, U], 1)).toEqual([
            { type: "fold", start: 0, end: 2 },
            { type: "block", index: 2 },
            { type: "block", index: 3 },
            { type: "block", index: 4 },
            { type: "fold", start: 5, end: 7 },
            { type: "block", index: 7 },
            { type: "block", index: 8 },
            { type: "block", index: 9 },
            { type: "fold", start: 10, end: 12 },
        ]);
    });

    it("never folds a single unchanged block", () => {
        expect(foldUnchangedBlocks([U, D, U, U, U, C], 1)).toEqual([
            { type: "block", index: 0 },
            { type: "block", index: 1 },
            { type: "block", index: 2 },
            { type: "block", index: 3 },
            { type: "block", index: 4 },
            { type: "block", index: 5 },
        ]);
    });

    it("folds everything when nothing changed", () => {
        expect(foldUnchangedBlocks([U, U, U], 1)).toEqual([
            { type: "fold", start: 0, end: 3 },
        ]);
    });

    it("shows the blocks of an expanded fold", () => {
        expect(foldUnchangedBlocks([U, U, U, C], 0, new Set([0]))).toEqual([
            { type: "block", index: 0 },
            { type: "block", index: 1 },
            { type: "block", index: 2 },
            { type: "block", index: 3 },
        ]);
    });

    it("handles an empty comparison", () => {
        expect(foldUnchangedBlocks([], 1)).toEqual([]);
    });
});
