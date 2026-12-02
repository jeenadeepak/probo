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

import { Table } from "@probo/ui/src/v2/Table/Table";
import { TableBody } from "@probo/ui/src/v2/Table/TableBody";
import { TableColumnHeaderCell } from "@probo/ui/src/v2/Table/TableColumnHeaderCell";
import { TableHeader } from "@probo/ui/src/v2/Table/TableHeader";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { type ReactNode, useId } from "react";
import { useTranslation } from "react-i18next";

import { upcomingItemColumnWidth, upcomingItems } from "../variants";

interface UpcomingItemListGroupProps {
  title: string;
  count: number;
  children: ReactNode;
}

export function UpcomingItemListGroup({ title, count, children }: UpcomingItemListGroupProps) {
  const { t } = useTranslation("organizations/my-work");
  const headingId = useId();
  const { group, groupTitle } = upcomingItems();

  return (
    <section className={group()} aria-labelledby={headingId}>
      <div className={groupTitle()}>
        <Heading id={headingId} level={2} size={3} weight="medium" highContrast>
          {title}
        </Heading>
        <Text size={2} color="faint">{count}</Text>
      </div>
      <Table size={2} variant="surface" layout="fixed">
        <TableHeader>
          <TableRow align="center">
            <TableColumnHeaderCell width={upcomingItemColumnWidth.type}>
              {t("columns.type")}
            </TableColumnHeaderCell>
            <TableColumnHeaderCell>{t("columns.title")}</TableColumnHeaderCell>
            <TableColumnHeaderCell width={upcomingItemColumnWidth.date}>
              {t("columns.date")}
            </TableColumnHeaderCell>
            <TableColumnHeaderCell width={upcomingItemColumnWidth.status}>
              {t("columns.status")}
            </TableColumnHeaderCell>
          </TableRow>
        </TableHeader>
        <TableBody>{children}</TableBody>
      </Table>
    </section>
  );
}
