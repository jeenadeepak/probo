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

import { RedlineBlock } from "@probo/ui/src/v2/Redline/RedlineBlock";
import { RedlineDeletion } from "@probo/ui/src/v2/Redline/RedlineDeletion";
import { RedlineInsertion } from "@probo/ui/src/v2/Redline/RedlineInsertion";
import { Fragment } from "react";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { DocumentVersionChangesDialogBlock_block$key } from "#/__generated__/core/DocumentVersionChangesDialogBlock_block.graphql";

const documentVersionChangesDialogBlockFragment = graphql`
  fragment DocumentVersionChangesDialogBlock_block on DocumentVersionComparisonBlock {
    change
    blockType
    segments {
      change
      text
    }
  }
`;

const blockChanges = {
  UNCHANGED: "unchanged",
  INSERTED: "inserted",
  DELETED: "deleted",
  CHANGED: "changed",
} as const;

function blockKind(blockType: string) {
  switch (blockType) {
    case "heading":
      return "heading";
    case "listItem":
    case "taskItem":
      return "listItem";
    case "codeBlock":
      return "code";
    case "blockquote":
      return "quote";
    default:
      return "paragraph";
  }
}

interface DocumentVersionChangesDialogBlockProps {
  blockKey: DocumentVersionChangesDialogBlock_block$key;
}

// One block of the redline, with its inserted and deleted runs marked.
export function DocumentVersionChangesDialogBlock({ blockKey }: DocumentVersionChangesDialogBlockProps) {
  const block = useFragment(documentVersionChangesDialogBlockFragment, blockKey);
  const { t } = useTranslation("organizations/documents");

  let placeholder: string | null = null;
  if (block.segments.length === 0) {
    if (block.blockType === "image") {
      placeholder = t("details.approvals.changes.image");
    } else if (block.blockType === "horizontalRule") {
      placeholder = t("details.approvals.changes.divider");
    }
  }

  return (
    <RedlineBlock change={blockChanges[block.change]} kind={blockKind(block.blockType)}>
      {placeholder}
      {block.segments.map((segment, index) => {
        switch (segment.change) {
          case "INSERTED":
            return <RedlineInsertion key={index}>{segment.text}</RedlineInsertion>;
          case "DELETED":
            return <RedlineDeletion key={index}>{segment.text}</RedlineDeletion>;
          default:
            return <Fragment key={index}>{segment.text}</Fragment>;
        }
      })}
    </RedlineBlock>
  );
}
