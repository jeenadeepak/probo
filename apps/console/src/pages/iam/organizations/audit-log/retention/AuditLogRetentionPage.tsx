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

import { CaretLeftIcon } from "@phosphor-icons/react";
import { usePageTitle } from "@probo/hooks";
import { Link } from "@probo/ui/src/v2/Link/Link";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useTranslation } from "react-i18next";
import { type PreloadedQuery, usePreloadedQuery } from "react-relay";
import { graphql } from "relay-runtime";

import type { AuditLogRetentionPageQuery } from "#/__generated__/iam/AuditLogRetentionPageQuery.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { NotFoundError } from "#/lib/relay/errors";

import { auditLogPath } from "../_lib/auditLogPath";

import { AuditLogRetentionForm } from "./_components/AuditLogRetentionForm";
import { auditLogRetentionPage } from "./_components/variants";

const RETENTION_NS = "iam/organizations/audit-log/retention";

export const auditLogRetentionPageQuery = graphql`
  query AuditLogRetentionPageQuery($organizationId: ID!) {
    organization: node(id: $organizationId) @required(action: THROW) {
      __typename
      ... on Organization {
        ...AuditLogRetentionForm_organization
      }
    }
  }
`;

interface AuditLogRetentionPageProps {
  queryRef: PreloadedQuery<AuditLogRetentionPageQuery>;
}

export function AuditLogRetentionPage({ queryRef }: AuditLogRetentionPageProps) {
  const { t } = useTranslation(RETENTION_NS);
  const organizationId = useOrganizationId();
  const { root, back, intro } = auditLogRetentionPage();
  usePageTitle(t("page.title"));

  const { organization } = usePreloadedQuery<AuditLogRetentionPageQuery>(
    auditLogRetentionPageQuery,
    queryRef,
  );
  if (organization.__typename !== "Organization") {
    throw new NotFoundError(t("page.notFound"));
  }

  return (
    <div className={root()}>
      <Link
        to={auditLogPath(organizationId)}
        size={2}
        color="neutral"
        underline={false}
        iconStart={<CaretLeftIcon />}
        className={back()}
      >
        {t("page.back")}
      </Link>
      <div className={intro()}>
        <Heading level={1} size={6} weight="medium" highContrast>
          {t("page.title")}
        </Heading>
        <Text size={2}>
          {t("page.description")}
        </Text>
      </div>
      <AuditLogRetentionForm organizationKey={organization} />
    </div>
  );
}
