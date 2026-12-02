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

import { dateTimeFormat } from "@probo/i18n";
import { Badge } from "@probo/ui/src/v2/Badge/Badge";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Card } from "@probo/ui/src/v2/Card/Card";
import { Field } from "@probo/ui/src/v2/form/Field";
import { Textarea } from "@probo/ui/src/v2/form/Textarea";
import { SegmentedControl } from "@probo/ui/src/v2/SegmentedControl/SegmentedControl";
import { SegmentedControlItem } from "@probo/ui/src/v2/SegmentedControl/SegmentedControlItem";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { FindingVerificationsSection_finding$key } from "#/__generated__/core/FindingVerificationsSection_finding.graphql";
import type { FindingVerificationsSectionVerifyMutation } from "#/__generated__/core/FindingVerificationsSectionVerifyMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";

import { findingsPage } from "./variants";

const findingVerificationsSectionFragment = graphql`
  fragment FindingVerificationsSection_finding on Finding {
    id
    status
    canVerify: permission(action: "core:finding:verify")
    verifications {
      result
      notes
      verifiedAt
      verifier {
        id
        fullName
      }
    }
  }
`;

const verifyFindingMutation = graphql`
  mutation FindingVerificationsSectionVerifyMutation($input: VerifyFindingInput!) {
    verifyFinding(input: $input) {
      finding {
        id
        status
        ...FindingVerificationsSection_finding
      }
    }
  }
`;

type VerificationResult = "EFFECTIVE" | "NOT_EFFECTIVE";

const unverifiableStatuses = new Set(["CLOSED", "RISK_ACCEPTED", "FALSE_POSITIVE"]);

interface FindingVerificationsSectionProps {
  findingKey: FindingVerificationsSection_finding$key;
}

export function FindingVerificationsSection({ findingKey }: FindingVerificationsSectionProps) {
  const { t, i18n } = useTranslation("organizations/findings");
  const finding = useFragment(findingVerificationsSectionFragment, findingKey);
  const [verifyFinding, isVerifying] = useMutation<FindingVerificationsSectionVerifyMutation>(
    verifyFindingMutation,
    { errorToast: t("details.verifications.verifyError") },
  );
  const [open, setOpen] = useState(false);
  const [result, setResult] = useState<VerificationResult>("EFFECTIVE");
  const [notes, setNotes] = useState("");
  const { links, section, pendingLink, pendingActions } = findingsPage();
  const canVerify = finding.canVerify && !unverifiableStatuses.has(finding.status);

  async function submit() {
    if (notes.trim() === "") {
      return;
    }
    try {
      await verifyFinding({
        variables: {
          input: {
            findingId: finding.id,
            result,
            notes: notes.trim(),
          },
        },
      });
      setOpen(false);
      setResult("EFFECTIVE");
      setNotes("");
    } catch {
      // The mutation hook already reported the failure.
    }
  }

  return (
    <Card variant="soft" size={2}>
      <div className={section()}>
        <Heading level={2} size={2} weight="medium">
          {t("details.verifications.title")}
        </Heading>
        {canVerify && !open && (
          <Button variant="soft" color="neutral" onClick={() => setOpen(true)}>
            {t("details.verifications.verify")}
          </Button>
        )}
        {open && (
          <div className={pendingLink()}>
            <Text size={2} color="faint">{t("details.verifications.help")}</Text>
            <SegmentedControl
              size={1}
              value={result}
              aria-label={t("details.verifications.result")}
              onValueChange={(value) => {
                if (value === "EFFECTIVE" || value === "NOT_EFFECTIVE") {
                  setResult(value);
                }
              }}
            >
              <SegmentedControlItem value="EFFECTIVE">
                {t("details.verifications.results.effective")}
              </SegmentedControlItem>
              <SegmentedControlItem value="NOT_EFFECTIVE">
                {t("details.verifications.results.notEffective")}
              </SegmentedControlItem>
            </SegmentedControl>
            <Field label={t("details.verifications.notes")}>
              <Textarea
                value={notes}
                placeholder={t("details.verifications.notesPlaceholder")}
                disabled={isVerifying}
                onChange={event => setNotes(event.target.value)}
              />
            </Field>
            <div className={pendingActions()}>
              <Button
                variant="ghost"
                color="neutral"
                disabled={isVerifying}
                onClick={() => {
                  setOpen(false);
                  setNotes("");
                }}
              >
                {t("details.verifications.cancel")}
              </Button>
              <Button
                variant="solid"
                disabled={isVerifying || notes.trim() === ""}
                loading={isVerifying}
                onClick={() => {
                  void submit();
                }}
              >
                {t("details.verifications.record")}
              </Button>
            </div>
          </div>
        )}
        {finding.verifications.length === 0
          ? <Text size={2} color="faint">{t("details.verifications.empty")}</Text>
          : (
              <div className={links()}>
                {finding.verifications.map(verification => (
                  <div key={verification.verifiedAt} className="flex flex-col gap-1">
                    <div className="flex flex-wrap items-center gap-2">
                      <Badge
                        variant="soft"
                        color={verification.result === "EFFECTIVE" ? "green" : "red"}
                      >
                        {verification.result === "EFFECTIVE"
                          ? t("details.verifications.results.effective")
                          : t("details.verifications.results.notEffective")}
                      </Badge>
                      <Text size={1} color="faint">
                        {t("details.verifications.by", {
                          name: verification.verifier.fullName,
                          date: dateTimeFormat(i18n.language, verification.verifiedAt),
                        })}
                      </Text>
                    </div>
                    <Text size={2} className="whitespace-pre-wrap">{verification.notes}</Text>
                  </div>
                ))}
              </div>
            )}
      </div>
    </Card>
  );
}
