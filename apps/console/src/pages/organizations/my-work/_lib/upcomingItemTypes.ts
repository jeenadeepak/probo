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

export const upcomingItemTypes = [
  "TASK_DEADLINE",
  "EVIDENCE_DUE",
  "CONTROL_TEST_DUE",
  "OBLIGATION_DUE",
  "FINDING_DUE",
  "PROCESSING_ACTIVITY_REVIEW",
  "AI_SYSTEM_REVIEW",
  "DOCUMENT_APPROVAL",
  "DOCUMENT_SIGNATURE",
] as const;

export type UpcomingItemType = (typeof upcomingItemTypes)[number];

const upcomingItemTypeKeys = {
  TASK_DEADLINE: "taskDeadline",
  EVIDENCE_DUE: "evidenceDue",
  CONTROL_TEST_DUE: "controlTestDue",
  OBLIGATION_DUE: "obligationDue",
  FINDING_DUE: "findingDue",
  PROCESSING_ACTIVITY_REVIEW: "processingActivityReview",
  AI_SYSTEM_REVIEW: "aiSystemReview",
  DOCUMENT_APPROVAL: "documentApproval",
  DOCUMENT_SIGNATURE: "documentSignature",
} as const satisfies Record<UpcomingItemType, string>;

export function isUpcomingItemType(value: string): value is UpcomingItemType {
  return (upcomingItemTypes as readonly string[]).includes(value);
}

// Requests waiting for the member's decision have no due date: their date is
// the day they were requested.
export function isWaitingForDecision(type: string): boolean {
  return type === "DOCUMENT_APPROVAL" || type === "DOCUMENT_SIGNATURE";
}

// Translation key under "types" for an item type. A type added to the API
// after this build falls back to "other".
export function upcomingItemTypeKey(type: string): string {
  return isUpcomingItemType(type) ? upcomingItemTypeKeys[type] : "other";
}
