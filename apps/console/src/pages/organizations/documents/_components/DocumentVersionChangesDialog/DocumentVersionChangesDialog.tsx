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

import { GitDiffIcon, SpinnerGapIcon } from "@phosphor-icons/react";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Dialog } from "@probo/ui/src/v2/Dialog/Dialog";
import { DialogBody } from "@probo/ui/src/v2/Dialog/DialogBody";
import { DialogClose } from "@probo/ui/src/v2/Dialog/DialogClose";
import { DialogFooter } from "@probo/ui/src/v2/Dialog/DialogFooter";
import { DialogHeader } from "@probo/ui/src/v2/Dialog/DialogHeader";
import { DialogPopup } from "@probo/ui/src/v2/Dialog/DialogPopup";
import { DialogTitle } from "@probo/ui/src/v2/Dialog/DialogTitle";
import { ErrorBoundary } from "@probo/ui/src/v2/ErrorBoundary/ErrorBoundary";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { Suspense, useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, useFragment, useQueryLoader } from "react-relay";

import type { DocumentVersionChangesDialog_version$key } from "#/__generated__/core/DocumentVersionChangesDialog_version.graphql";
import type { DocumentVersionChangesDialogContentQuery } from "#/__generated__/core/DocumentVersionChangesDialogContentQuery.graphql";

import { documentVersionChanges } from "../../variants";

import {
  DocumentVersionChangesDialogContent,
  documentVersionChangesDialogContentQuery,
} from "./DocumentVersionChangesDialogContent";

const documentVersionChangesDialogFragment = graphql`
  fragment DocumentVersionChangesDialog_version on DocumentVersion {
    id
  }
`;

interface DocumentVersionChangesDialogProps {
  versionKey: DocumentVersionChangesDialog_version$key;
}

// "View changes" on an approval request: opens the changes of the version
// against the version it is compared with by default. The changes load when
// the dialog opens.
export function DocumentVersionChangesDialog({ versionKey }: DocumentVersionChangesDialogProps) {
  const version = useFragment(documentVersionChangesDialogFragment, versionKey);
  const { t } = useTranslation("organizations/documents");
  const [open, setOpen] = useState(false);
  const [queryRef, loadChanges] = useQueryLoader<DocumentVersionChangesDialogContentQuery>(
    documentVersionChangesDialogContentQuery,
  );
  const slots = documentVersionChanges();

  return (
    <>
      <Button
        size={1}
        variant="ghost"
        color="neutral"
        iconStart={<GitDiffIcon />}
        onClick={() => {
          loadChanges({ versionId: version.id }, { fetchPolicy: "store-or-network" });
          setOpen(true);
        }}
      >
        {t("details.approvals.changes.view")}
      </Button>
      <Dialog open={open} onOpenChange={setOpen}>
        <DialogPopup className={slots.popup()}>
          <ErrorBoundary
            fallback={(
              <>
                <DialogHeader>
                  <DialogTitle>{t("details.approvals.changes.titleWithoutBase")}</DialogTitle>
                </DialogHeader>
                <DialogBody>
                  <Text size={2} color="red">
                    {t("details.approvals.changes.error")}
                  </Text>
                </DialogBody>
              </>
            )}
          >
            <Suspense
              fallback={(
                <>
                  <DialogHeader>
                    <DialogTitle>{t("details.approvals.changes.titleWithoutBase")}</DialogTitle>
                  </DialogHeader>
                  <DialogBody className={slots.loading()}>
                    <SpinnerGapIcon className={slots.spinner()} />
                  </DialogBody>
                </>
              )}
            >
              {queryRef != null && <DocumentVersionChangesDialogContent queryRef={queryRef} />}
            </Suspense>
          </ErrorBoundary>
          <DialogFooter>
            <DialogClose
              render={(
                <Button variant="soft" color="neutral">
                  {t("details.approvals.changes.close")}
                </Button>
              )}
            />
          </DialogFooter>
        </DialogPopup>
      </Dialog>
    </>
  );
}
