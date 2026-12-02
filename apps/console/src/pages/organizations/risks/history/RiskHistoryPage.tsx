// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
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

import { dateTimeFormat } from "@probo/i18n";
import { Button, Card } from "@probo/ui";
import { useTranslation } from "react-i18next";
import {
  graphql,
  type PreloadedQuery,
  usePreloadedQuery,
  useRefetchableFragment,
} from "react-relay";

import type { RiskHistoryPage_risk$key } from "#/__generated__/core/RiskHistoryPage_risk.graphql";
import type { RiskHistoryPageQuery } from "#/__generated__/core/RiskHistoryPageQuery.graphql";
import type { RiskHistoryPageRefetchQuery } from "#/__generated__/core/RiskHistoryPageRefetchQuery.graphql";
import type { CursorPaginationVariables } from "#/lib/relay/useCursorPagination";
import { useCursorPagination } from "#/lib/relay/useCursorPagination";

const PAGE_SIZE = 20;

export const riskHistoryPageQuery = graphql`
  query RiskHistoryPageQuery($riskId: ID!) {
    node(id: $riskId) {
      __typename
      ... on Risk {
        ...RiskHistoryPage_risk
      }
    }
  }
`;

const riskHistoryPageFragment = graphql`
  fragment RiskHistoryPage_risk on Risk
  @refetchable(queryName: "RiskHistoryPageRefetchQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 20 }
    after: { type: "CursorKey", defaultValue: null }
    last: { type: "Int", defaultValue: null }
    before: { type: "CursorKey", defaultValue: null }
  ) {
    changeEvents(
      first: $first
      after: $after
      last: $last
      before: $before
      orderBy: { field: OBSERVED_AT, direction: DESC }
    ) {
      pageInfo {
        hasNextPage
        hasPreviousPage
        startCursor
        endCursor
      }
      edges {
        node {
          id
          changeType
          before
          after
          observedAt
          actor {
            fullName
          }
        }
      }
    }
  }
`;

function formatChangeJSON(value: string | null | undefined) {
  if (value == null || value === "") {
    return "";
  }

  try {
    return JSON.stringify(JSON.parse(value), null, 2);
  } catch {
    return value;
  }
}

interface RiskHistoryPageProps {
  queryRef: PreloadedQuery<RiskHistoryPageQuery>;
}

export default function RiskHistoryPage({ queryRef }: RiskHistoryPageProps) {
  const data = usePreloadedQuery<RiskHistoryPageQuery>(riskHistoryPageQuery, queryRef);
  if (data.node?.__typename !== "Risk") {
    throw new Error("Risk not found");
  }

  return <RiskChangeHistory risk={data.node} />;
}

function RiskChangeHistory({ risk }: { risk: RiskHistoryPage_risk$key }) {
  const { t, i18n } = useTranslation();
  const [data, refetch] = useRefetchableFragment<
    RiskHistoryPageRefetchQuery,
    RiskHistoryPage_risk$key
  >(
    riskHistoryPageFragment,
    risk,
  );
  const connection = data.changeEvents;
  const { isPending, goPrevious, goNext } = useCursorPagination(
    (variables: CursorPaginationVariables) => {
      refetch(variables, { fetchPolicy: "store-or-network" });
    },
    connection.pageInfo,
    PAGE_SIZE,
  );
  const events = connection.edges.map(edge => edge.node);

  return (
    <Card className="space-y-4" padded asChild>
      <section aria-busy={isPending}>
        {events.length === 0
          ? (
              <p className="text-sm text-txt-tertiary">
                {t("riskHistoryPage.empty")}
              </p>
            )
          : (
              <ol className="space-y-4">
                {events.map((event) => {
                  const before = formatChangeJSON(event.before);
                  const after = formatChangeJSON(event.after);

                  return (
                    <li key={event.id} className="space-y-2 border-t border-border-subtle pt-4 first:border-t-0 first:pt-0">
                      <div className="flex items-baseline justify-between gap-4">
                        <span className="font-medium">
                          {t(`riskHistoryPage.types.${event.changeType}`)}
                        </span>
                        <span className="text-sm text-txt-tertiary">
                          {dateTimeFormat(i18n.language, event.observedAt)}
                        </span>
                      </div>
                      {event.actor?.fullName && (
                        <p className="text-sm text-txt-secondary">{event.actor.fullName}</p>
                      )}
                      {before !== "" && (
                        <pre className="overflow-x-auto text-xs">
                          {t("riskHistoryPage.before")}
                          {"\n"}
                          {before}
                        </pre>
                      )}
                      {after !== "" && (
                        <pre className="overflow-x-auto text-xs">
                          {t("riskHistoryPage.after")}
                          {"\n"}
                          {after}
                        </pre>
                      )}
                    </li>
                  );
                })}
              </ol>
            )}
        {(connection.pageInfo.hasPreviousPage || connection.pageInfo.hasNextPage) && (
          <div className="flex justify-end gap-2">
            <Button
              type="button"
              variant="secondary"
              disabled={!connection.pageInfo.hasPreviousPage || isPending}
              onClick={goPrevious}
            >
              {t("riskHistoryPage.previous")}
            </Button>
            <Button
              type="button"
              variant="secondary"
              disabled={!connection.pageInfo.hasNextPage || isPending}
              onClick={goNext}
            >
              {t("riskHistoryPage.next")}
            </Button>
          </div>
        )}
      </section>
    </Card>
  );
}
