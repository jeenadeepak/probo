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

import { Callout } from "@probo/ui/src/v2/Callout/Callout";
import { useEffect, useRef, useTransition } from "react";
import { useTranslation } from "react-i18next";
import { useRefetchableFragment } from "react-relay";
import { graphql } from "relay-runtime";

import type { UpcomingItemsSection_organization$key } from "#/__generated__/core/UpcomingItemsSection_organization.graphql";
import type { UpcomingItemsSectionRefetchQuery } from "#/__generated__/core/UpcomingItemsSectionRefetchQuery.graphql";

import { useMyWorkFilters } from "../_lib/useMyWorkFilters";

import { UpcomingItemCalendar } from "./UpcomingItemCalendar/UpcomingItemCalendar";
import { UpcomingItemList } from "./UpcomingItemList/UpcomingItemList";
import { myWorkPage } from "./variants";

const upcomingItemsSectionFragment = graphql`
  fragment UpcomingItemsSection_organization on Organization
  @refetchable(queryName: "UpcomingItemsSectionRefetchQuery")
  @argumentDefinitions(
    filter: { type: "UpcomingItemFilter", defaultValue: null }
  ) {
    upcomingItems(filter: $filter) {
      capped
      ...UpcomingItemList_upcomingItems
      ...UpcomingItemCalendar_upcomingItems
    }
  }
`;

interface UpcomingItemsSectionProps {
  organizationKey: UpcomingItemsSection_organization$key;
}

export function UpcomingItemsSection({ organizationKey }: UpcomingItemsSectionProps) {
  const { t } = useTranslation("organizations/my-work");
  const filters = useMyWorkFilters();
  const [isPending, startTransition] = useTransition();
  const [organization, refetch] = useRefetchableFragment<
    UpcomingItemsSectionRefetchQuery,
    UpcomingItemsSection_organization$key
  >(upcomingItemsSectionFragment, organizationKey);
  const filterRef = useRef(filters.filter);
  const filterKey = JSON.stringify(filters.filter);
  const loadedFilterKey = useRef(filterKey);

  useEffect(() => {
    filterRef.current = filters.filter;
  }, [filters.filter]);

  useEffect(() => {
    if (loadedFilterKey.current === filterKey) {
      return;
    }

    loadedFilterKey.current = filterKey;
    startTransition(() => {
      refetch({ filter: filterRef.current }, { fetchPolicy: "store-or-network" });
    });
  }, [filterKey, refetch]);

  const { section } = myWorkPage({ pending: isPending });
  const { upcomingItems } = organization;

  return (
    <div aria-busy={isPending} className={section()}>
      {upcomingItems.capped && (
        <Callout color="amber">{t("capped")}</Callout>
      )}
      {filters.view === "month"
        ? <UpcomingItemCalendar upcomingItemsKey={upcomingItems} />
        : <UpcomingItemList upcomingItemsKey={upcomingItems} />}
    </div>
  );
}
