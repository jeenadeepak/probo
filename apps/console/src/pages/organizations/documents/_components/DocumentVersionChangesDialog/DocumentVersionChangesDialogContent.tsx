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

import {
  foldUnchangedBlocks,
  getDocumentClassificationLabel,
  getDocumentTypeLabel,
} from "@probo/helpers";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { DialogBody } from "@probo/ui/src/v2/Dialog/DialogBody";
import { DialogDescription } from "@probo/ui/src/v2/Dialog/DialogDescription";
import { DialogHeader } from "@probo/ui/src/v2/Dialog/DialogHeader";
import { DialogTitle } from "@probo/ui/src/v2/Dialog/DialogTitle";
import { Redline } from "@probo/ui/src/v2/Redline/Redline";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, type PreloadedQuery, usePreloadedQuery } from "react-relay";

import type { DocumentVersionChangesDialogContentQuery } from "#/__generated__/core/DocumentVersionChangesDialogContentQuery.graphql";

import { documentVersionChanges } from "../../variants";

import { DocumentVersionChangesDialogBlock } from "./DocumentVersionChangesDialogBlock";

export const documentVersionChangesDialogContentQuery = graphql`
  query DocumentVersionChangesDialogContentQuery($versionId: ID!) {
    node(id: $versionId) {
      __typename
      ... on DocumentVersion {
        changelog
        changes {
          baseVersion {
            major
            minor
          }
          changedBlockCount
          propertyChanges {
            property
            oldValue
            newValue
          }
          blocks {
            change
            ...DocumentVersionChangesDialogBlock_block
          }
        }
      }
    }
  }
`;

// How many unchanged blocks stay visible around a change.
const unchangedContext = 1;

interface DocumentVersionChangesDialogContentProps {
  queryRef: PreloadedQuery<DocumentVersionChangesDialogContentQuery>;
}

// The changelog, the property changes and the content redline of a version,
// against the version it is compared with by default.
export function DocumentVersionChangesDialogContent({ queryRef }: DocumentVersionChangesDialogContentProps) {
  const data = usePreloadedQuery<DocumentVersionChangesDialogContentQuery>(
    documentVersionChangesDialogContentQuery,
    queryRef,
  );
  const { t } = useTranslation("organizations/documents");
  const { t: tApp } = useTranslation();
  const [expanded, setExpanded] = useState<ReadonlySet<number>>(new Set());
  const slots = documentVersionChanges();

  const version = data.node.__typename === "DocumentVersion" ? data.node : null;
  const changes = version?.changes ?? null;

  if (version == null || changes == null) {
    return (
      <>
        <DialogHeader>
          <DialogTitle>{t("details.approvals.changes.titleWithoutBase")}</DialogTitle>
        </DialogHeader>
        <DialogBody>
          <Text size={2} color="neutral">
            {t("details.approvals.changes.noBase")}
          </Text>
        </DialogBody>
      </>
    );
  }

  const entries = foldUnchangedBlocks(
    changes.blocks.map(block => block.change),
    unchangedContext,
    expanded,
  );

  function propertyValue(property: string, value: string) {
    switch (property) {
      case "DOCUMENT_TYPE":
        return getDocumentTypeLabel(tApp, value) ?? value;
      case "CLASSIFICATION":
        return getDocumentClassificationLabel(tApp, value) ?? value;
      default:
        return value;
    }
  }

  return (
    <>
      <DialogHeader>
        <DialogTitle>
          {t("details.approvals.changes.title", {
            major: changes.baseVersion.major,
            minor: changes.baseVersion.minor,
          })}
        </DialogTitle>
        <DialogDescription>
          {changes.changedBlockCount > 0
            ? t("details.approvals.changes.count", { count: changes.changedBlockCount })
            : t("details.approvals.changes.none")}
        </DialogDescription>
      </DialogHeader>
      <DialogBody className={slots.body()}>
        {version.changelog !== "" && (
          <section className={slots.section()}>
            <Heading level={3} size={2} weight="medium" highContrast>
              {t("details.approvals.changes.changelog")}
            </Heading>
            <Text size={2} className={slots.changelog()}>
              {version.changelog}
            </Text>
          </section>
        )}
        {changes.propertyChanges.length > 0 && (
          <section className={slots.section()}>
            <Heading level={3} size={2} weight="medium" highContrast>
              {t("details.approvals.changes.properties")}
            </Heading>
            <dl className={slots.properties()}>
              {changes.propertyChanges.map(change => (
                <div key={change.property} className={slots.property()}>
                  <dt>
                    <Text size={2} color="neutral">
                      {t(`details.approvals.changes.property.${change.property}`)}
                    </Text>
                  </dt>
                  <dd className={slots.propertyValue()}>
                    <Text size={2} highContrast>
                      {t("details.approvals.changes.propertyChange", {
                        oldValue: propertyValue(change.property, change.oldValue),
                        newValue: propertyValue(change.property, change.newValue),
                      })}
                    </Text>
                  </dd>
                </div>
              ))}
            </dl>
          </section>
        )}
        <Redline>
          {entries.map(entry => entry.type === "fold"
            ? (
                <Button
                  key={`fold-${entry.start}`}
                  variant="ghost"
                  color="neutral"
                  size={1}
                  className={slots.fold()}
                  onClick={() => {
                    setExpanded(previous => new Set(previous).add(entry.start));
                  }}
                >
                  {t("details.approvals.changes.showUnchanged", { count: entry.end - entry.start })}
                </Button>
              )
            : (
                <DocumentVersionChangesDialogBlock
                  key={entry.index}
                  blockKey={changes.blocks[entry.index]}
                />
              ))}
        </Redline>
      </DialogBody>
    </>
  );
}
