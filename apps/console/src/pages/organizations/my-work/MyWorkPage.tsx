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

import { CalendarBlankIcon, ListIcon } from "@phosphor-icons/react";
import { usePageTitle } from "@probo/hooks";
import { SegmentedControl } from "@probo/ui/src/v2/SegmentedControl/SegmentedControl";
import { SegmentedControlItem } from "@probo/ui/src/v2/SegmentedControl/SegmentedControlItem";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useTranslation } from "react-i18next";
import { type PreloadedQuery, usePreloadedQuery } from "react-relay";
import { graphql } from "relay-runtime";

import type { MyWorkPageQuery } from "#/__generated__/core/MyWorkPageQuery.graphql";
import { NotFoundError } from "#/lib/relay/errors";

import { MyWorkPersonFilter } from "./_components/MyWorkPersonFilter";
import { MyWorkTypeFilter } from "./_components/MyWorkTypeFilter";
import { UpcomingItemsSection } from "./_components/UpcomingItemsSection";
import { myWorkPage } from "./_components/variants";
import { isMyWorkView, useMyWorkFilters } from "./_lib/useMyWorkFilters";

export const myWorkPageQuery = graphql`
  query MyWorkPageQuery($organizationId: ID!, $filter: UpcomingItemFilter) {
    organization: node(id: $organizationId) @required(action: THROW) {
      __typename
      ... on Organization {
        canListOthers: permission(action: "core:upcoming-item:list-any")
        ...UpcomingItemsSection_organization @arguments(filter: $filter)
      }
    }
  }
`;

interface MyWorkPageProps {
  queryRef: PreloadedQuery<MyWorkPageQuery>;
}

export function MyWorkPage({ queryRef }: MyWorkPageProps) {
  const { t } = useTranslation("organizations/my-work");
  const filters = useMyWorkFilters();
  const { organization } = usePreloadedQuery<MyWorkPageQuery>(myWorkPageQuery, queryRef);

  usePageTitle(t("page.title"));

  if (organization.__typename !== "Organization") {
    throw new NotFoundError("invalid type for organization node");
  }

  const { root, intro, toolbar, filters: filtersSlot, filter } = myWorkPage();

  return (
    <div className={root()}>
      <div className={intro()}>
        <Heading level={1} size={6} weight="medium" highContrast>
          {t("page.title")}
        </Heading>
        <Text size={2} color="faint">{t("page.description")}</Text>
      </div>
      <div className={toolbar()}>
        <SegmentedControl
          size={2}
          value={filters.view}
          aria-label={t("views.label")}
          onValueChange={(value) => {
            if (isMyWorkView(value)) {
              filters.setView(value);
            }
          }}
        >
          <SegmentedControlItem value="list">
            <ListIcon />
            {t("views.list")}
          </SegmentedControlItem>
          <SegmentedControlItem value="month">
            <CalendarBlankIcon />
            {t("views.month")}
          </SegmentedControlItem>
        </SegmentedControl>
        <div className={filtersSlot()}>
          <div className={filter()}>
            <MyWorkTypeFilter />
          </div>
          {organization.canListOthers && (
            <div className={filter()}>
              <MyWorkPersonFilter />
            </div>
          )}
        </div>
      </div>
      <UpcomingItemsSection organizationKey={organization} />
    </div>
  );
}
