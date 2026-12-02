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

import { Link } from "@probo/ui/src/v2/Link/Link";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useTranslation } from "react-i18next";
import { useFragment } from "react-relay";
import { graphql } from "relay-runtime";

import type { UpcomingItemCalendarItem_upcomingItem$key } from "#/__generated__/core/UpcomingItemCalendarItem_upcomingItem.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";

import { upcomingItemPath } from "../../_lib/upcomingItemPath";
import { upcomingItemTypeKey } from "../../_lib/upcomingItemTypes";
import { upcomingItemCalendar } from "../variants";

const upcomingItemCalendarItemFragment = graphql`
  fragment UpcomingItemCalendarItem_upcomingItem on UpcomingItem {
    type
    title
    record {
      __typename
      id
    }
  }
`;

interface UpcomingItemCalendarItemProps {
  upcomingItemKey: UpcomingItemCalendarItem_upcomingItem$key;
}

export function UpcomingItemCalendarItem({ upcomingItemKey }: UpcomingItemCalendarItemProps) {
  const { t } = useTranslation("organizations/my-work");
  const organizationId = useOrganizationId();
  const item = useFragment(upcomingItemCalendarItemFragment, upcomingItemKey);
  const path = upcomingItemPath(organizationId, item.record.__typename, item.record.id);
  const title = item.title || t("values.untitled");
  const { item: itemSlot, itemLink, itemTitle } = upcomingItemCalendar();

  return (
    <div className={itemSlot()}>
      <Text size={1} color="faint">
        {t(`types.${upcomingItemTypeKey(item.type)}`)}
      </Text>
      {path != null
        ? (
            <Link
              to={path}
              size={1}
              color="neutral"
              highContrast
              underline={false}
              className={itemLink()}
              title={title}
            >
              <Text size={1} color="current" className={itemTitle()}>{title}</Text>
            </Link>
          )
        : <Text size={1} highContrast className={itemTitle()}>{title}</Text>}
    </div>
  );
}
