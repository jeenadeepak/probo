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

import { usePageTitle } from "@probo/hooks";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useTranslation } from "react-i18next";
import { graphql, type PreloadedQuery, usePreloadedQuery } from "react-relay";

import type { ApprovalSettingsPageQuery } from "#/__generated__/core/ApprovalSettingsPageQuery.graphql";
import { NotFoundError } from "#/lib/relay/errors";

import { ApprovalSettingsForm } from "./_components/ApprovalSettingsForm";
import { approvalSettingsPage } from "./variants";

export const approvalSettingsPageQuery = graphql`
  query ApprovalSettingsPageQuery($organizationId: ID!) {
    organization: node(id: $organizationId) @required(action: THROW) {
      __typename
      ... on Organization {
        ...ApprovalSettingsForm_organization
      }
    }
  }
`;

interface ApprovalSettingsPageProps {
  queryRef: PreloadedQuery<ApprovalSettingsPageQuery>;
}

export function ApprovalSettingsPage({ queryRef }: ApprovalSettingsPageProps) {
  const { t } = useTranslation("organizations/settings/approvals");
  const { root, header } = approvalSettingsPage();
  const title = t("page.title");
  usePageTitle(title);

  const { organization } = usePreloadedQuery<ApprovalSettingsPageQuery>(
    approvalSettingsPageQuery,
    queryRef,
  );
  if (organization.__typename !== "Organization") {
    throw new NotFoundError(t("page.notFound"));
  }

  return (
    <div className={root()}>
      <div className={header()}>
        <Heading level={1} size={6} weight="medium" highContrast>
          {title}
        </Heading>
        <Text size={2} color="neutral">
          {t("page.description")}
        </Text>
      </div>
      <ApprovalSettingsForm organizationKey={organization} />
    </div>
  );
}
