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

import type { AuditLogRetentionMode } from "#/__generated__/iam/AuditLogRetentionForm_organization.graphql";

// Periods offered in the select, in days. The server accepts any number of
// days in its range; other values use the custom choice.
export const RETENTION_PRESET_DAYS = [90, 365, 730, 1095, 1825, 2555, 3650] as const;

export const CUSTOM_CHOICE = "CUSTOM";

// A select value: SERVER_DEFAULT, KEEP_ALL, a preset number of days, or
// CUSTOM with the number of days typed separately.
export type RetentionChoice = string;

export interface RetentionRequest {
  mode: AuditLogRetentionMode;
  retentionDays: number | null;
}

export function choiceFromRetention(
  mode: AuditLogRetentionMode,
  retentionDays: number | null | undefined,
): { choice: RetentionChoice; customDays: string } {
  if (mode !== "DELETE_AFTER" || retentionDays == null) {
    return { choice: mode, customDays: "" };
  }

  if ((RETENTION_PRESET_DAYS as readonly number[]).includes(retentionDays)) {
    return { choice: String(retentionDays), customDays: "" };
  }

  return { choice: CUSTOM_CHOICE, customDays: String(retentionDays) };
}

// requestFromChoice returns null while a custom number of days is not a
// whole number between min and max.
export function requestFromChoice(
  choice: RetentionChoice,
  customDays: string,
  min: number,
  max: number,
): RetentionRequest | null {
  if (choice === "SERVER_DEFAULT" || choice === "KEEP_ALL") {
    return { mode: choice, retentionDays: null };
  }

  const raw = choice === CUSTOM_CHOICE ? customDays.trim() : choice;
  if (!/^\d+$/.test(raw)) {
    return null;
  }

  const days = Number(raw);
  if (days < min || days > max) {
    return null;
  }

  return { mode: "DELETE_AFTER", retentionDays: days };
}

export function sameRequest(
  a: RetentionRequest | null,
  b: RetentionRequest,
): boolean {
  return a != null && a.mode === b.mode && a.retentionDays === b.retentionDays;
}
