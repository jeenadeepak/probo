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

import { WarningIcon } from "@phosphor-icons/react";
import { isPastDueDate, toDateInput } from "@probo/helpers";
import { dateFormat } from "@probo/i18n";
import { Badge } from "@probo/ui/src/v2/Badge/Badge";
import { TableCell } from "@probo/ui/src/v2/Table/TableCell";
import { TableLink } from "@probo/ui/src/v2/Table/TableLink";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { TableRowHeaderCell } from "@probo/ui/src/v2/Table/TableRowHeaderCell";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useTranslation } from "react-i18next";
import { useFragment } from "react-relay";
import { graphql } from "relay-runtime";

import type { UpcomingItemListItem_upcomingItem$key } from "#/__generated__/core/UpcomingItemListItem_upcomingItem.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";

import { upcomingItemPath } from "../../_lib/upcomingItemPath";
import { isWaitingForDecision, upcomingItemTypeKey } from "../../_lib/upcomingItemTypes";
import { upcomingItemColumnWidth, upcomingItems } from "../variants";

const upcomingItemListItemFragment = graphql`
  fragment UpcomingItemListItem_upcomingItem on UpcomingItem {
    type
    date
    title
    status
    record {
      __typename
      id
    }
  }
`;

interface UpcomingItemListItemProps {
  upcomingItemKey: UpcomingItemListItem_upcomingItem$key;
}

export function UpcomingItemListItem({ upcomingItemKey }: UpcomingItemListItemProps) {
  const { i18n, t } = useTranslation("organizations/my-work");
  const organizationId = useOrganizationId();
  const item = useFragment(upcomingItemListItemFragment, upcomingItemKey);
  const path = upcomingItemPath(organizationId, item.record.__typename, item.record.id);
  const title = item.title || t("values.untitled");
  const day = dateFormat(i18n.language, toDateInput(item.date), { dateStyle: "medium" });
  const waiting = isWaitingForDecision(item.type);
  const overdue = !waiting && isPastDueDate(item.date);
  const { titleCell, title: titleSlot, date } = upcomingItems();

  return (
    <TableRow align="center" interactive={path != null}>
      <TableCell width={upcomingItemColumnWidth.type}>
        <Badge variant="soft" color="neutral">
          {t(`types.${upcomingItemTypeKey(item.type)}`)}
        </Badge>
      </TableCell>
      <TableRowHeaderCell className={titleCell()}>
        {path != null
          ? (
              <TableLink to={path}>
                <Text size={2} highContrast className={titleSlot()}>{title}</Text>
              </TableLink>
            )
          : <Text size={2} highContrast className={titleSlot()}>{title}</Text>}
      </TableRowHeaderCell>
      <TableCell width={upcomingItemColumnWidth.date}>
        {waiting
          ? <Text size={2}>{t("values.requested", { date: day })}</Text>
          : (
              <Text size={2} color={overdue ? "red" : "neutral"} className={date()}>
                {overdue && <WarningIcon aria-hidden />}
                {day}
              </Text>
            )}
      </TableCell>
      <TableCell width={upcomingItemColumnWidth.status}>
        {item.status != null && (
          <Text size={2} color="faint">
            {t(`statuses.${item.status.toLowerCase()}`, { defaultValue: item.status })}
          </Text>
        )}
      </TableCell>
    </TableRow>
  );
}
