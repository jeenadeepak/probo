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

import { todayAsDateInput } from "@probo/helpers";
import { useTranslation } from "react-i18next";
import { useFragment } from "react-relay";
import { graphql } from "relay-runtime";

import type { UpcomingItemList_upcomingItems$key } from "#/__generated__/core/UpcomingItemList_upcomingItems.graphql";

import {
  groupUpcomingItems,
  upcomingItemGroup,
  upcomingItemGroups,
} from "../../_lib/upcomingItemGroups";
import { upcomingItems } from "../variants";

import { UpcomingItemListGroup } from "./UpcomingItemListGroup";
import { UpcomingItemListItem } from "./UpcomingItemListItem";
import { UpcomingItemsEmpty } from "./UpcomingItemsEmpty";

const upcomingItemListFragment = graphql`
  fragment UpcomingItemList_upcomingItems on UpcomingItemList {
    items {
      type
      date
      record {
        id
      }
      ...UpcomingItemListItem_upcomingItem
    }
  }
`;

interface UpcomingItemListProps {
  upcomingItemsKey: UpcomingItemList_upcomingItems$key;
}

export function UpcomingItemList({ upcomingItemsKey }: UpcomingItemListProps) {
  const { t } = useTranslation("organizations/my-work");
  const { items } = useFragment(upcomingItemListFragment, upcomingItemsKey);
  const today = todayAsDateInput();
  const groups = groupUpcomingItems(items, item => upcomingItemGroup(item.type, item.date, today));
  const { root } = upcomingItems();

  if (items.length === 0) {
    return <UpcomingItemsEmpty />;
  }

  return (
    <div className={root()}>
      {upcomingItemGroups.map((group) => {
        const groupItems = groups[group];
        if (groupItems.length === 0) {
          return null;
        }

        return (
          <UpcomingItemListGroup
            key={group}
            title={t(`groups.${group}`)}
            count={groupItems.length}
          >
            {groupItems.map((item, index) => (
              <UpcomingItemListItem
                key={`${item.type}:${item.record.id}:${index}`}
                upcomingItemKey={item}
              />
            ))}
          </UpcomingItemListGroup>
        );
      })}
    </div>
  );
}
