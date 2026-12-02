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

import { foldUnchangedBlocks } from "@probo/helpers";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Redline } from "@probo/ui/src/v2/Redline/Redline";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";
import { tv } from "tailwind-variants/lite";

import type { ApprovalDocumentChanges_version$key } from "#/__generated__/core/ApprovalDocumentChanges_version.graphql";

import { ApprovalDocumentChangesBlock } from "./ApprovalDocumentChangesBlock";

const approvalDocumentChangesFragment = graphql`
  fragment ApprovalDocumentChanges_version on EmployeeDocumentVersion {
    changelog
    comparisonBase {
      major
      minor
    }
    changes {
      changedBlockCount
      propertyChanges {
        property
        oldValue
        newValue
      }
      blocks {
        change
        ...ApprovalDocumentChangesBlock_block
      }
    }
  }
`;

const approvalDocumentChanges = tv({
  slots: {
    root: [
      "mx-auto flex w-full max-w-3xl flex-col gap-8 rounded-4 bg-sand-1 p-8 shadow-2",
      "max-md:p-4",
    ],
    header: "flex flex-col gap-1",
    section: "flex flex-col gap-2",
    changelog: "whitespace-pre-wrap",
    properties: "m-0 grid grid-cols-[auto_1fr] gap-x-6 gap-y-1",
    property: "contents",
    propertyValue: "m-0",
    fold: "self-start",
  },
});

// How many unchanged blocks stay visible around a change.
const unchangedContext = 1;

interface ApprovalDocumentChangesProps {
  versionKey: ApprovalDocumentChanges_version$key;
}

// What changed since the comparison base: the changelog, the properties, and
// the content as a redline whose unchanged runs fold away.
export function ApprovalDocumentChanges({ versionKey }: ApprovalDocumentChangesProps) {
  const version = useFragment(approvalDocumentChangesFragment, versionKey);
  const { t } = useTranslation("approvals");
  const { t: tApp } = useTranslation();
  const [expanded, setExpanded] = useState<ReadonlySet<number>>(new Set());
  const slots = approvalDocumentChanges();

  const base = version.comparisonBase;
  const changes = version.changes;
  if (base == null || changes == null) {
    return null;
  }

  const entries = foldUnchangedBlocks(
    changes.blocks.map(block => block.change),
    unchangedContext,
    expanded,
  );

  function propertyValue(property: string, value: string) {
    switch (property) {
      case "DOCUMENT_TYPE":
        return tApp(`documents.types.${value.toLowerCase()}`);
      case "CLASSIFICATION":
        return tApp(`documents.classifications.${value.toLowerCase()}`);
      default:
        return value;
    }
  }

  return (
    <article className={slots.root()}>
      <header className={slots.header()}>
        <Heading level={2} size={5} weight="medium" highContrast>
          {t("changes.title", { major: base.major, minor: base.minor })}
        </Heading>
        <Text size={2} color="neutral">
          {changes.changedBlockCount > 0
            ? t("changes.count", { count: changes.changedBlockCount })
            : t("changes.none")}
        </Text>
      </header>
      {version.changelog !== "" && (
        <section className={slots.section()}>
          <Heading level={3} size={2} weight="medium" highContrast>
            {t("changes.changelog")}
          </Heading>
          <Text size={3} className={slots.changelog()}>
            {version.changelog}
          </Text>
        </section>
      )}
      {changes.propertyChanges.length > 0 && (
        <section className={slots.section()}>
          <Heading level={3} size={2} weight="medium" highContrast>
            {t("changes.properties")}
          </Heading>
          <dl className={slots.properties()}>
            {changes.propertyChanges.map(change => (
              <div key={change.property} className={slots.property()}>
                <dt>
                  <Text size={2} color="neutral">
                    {t(`changes.property.${change.property}`)}
                  </Text>
                </dt>
                <dd className={slots.propertyValue()}>
                  <Text size={2} highContrast>
                    {t("changes.propertyChange", {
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
                {t("changes.showUnchanged", { count: entry.end - entry.start })}
              </Button>
            )
          : (
              <ApprovalDocumentChangesBlock
                key={entry.index}
                blockKey={changes.blocks[entry.index]}
              />
            ))}
      </Redline>
    </article>
  );
}
