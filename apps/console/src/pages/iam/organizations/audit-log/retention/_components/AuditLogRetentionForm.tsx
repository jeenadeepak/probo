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

import { FloppyDiskIcon, TrashIcon, WarningIcon } from "@phosphor-icons/react";
import { dateTimeFormat } from "@probo/i18n";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Callout } from "@probo/ui/src/v2/Callout/Callout";
import { Card } from "@probo/ui/src/v2/Card/Card";
import { ConfirmDialog } from "@probo/ui/src/v2/Dialog/ConfirmDialog";
import { Field } from "@probo/ui/src/v2/form/Field";
import { TextField } from "@probo/ui/src/v2/form/TextField";
import { Select } from "@probo/ui/src/v2/Select/Select";
import { SelectItem } from "@probo/ui/src/v2/Select/SelectItem";
import { SelectPopup } from "@probo/ui/src/v2/Select/SelectPopup";
import { SelectTrigger } from "@probo/ui/src/v2/Select/SelectTrigger";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { type FormEvent, useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { fetchQuery, graphql, useFragment, useRelayEnvironment } from "react-relay";

import type { AuditLogRetentionForm_organization$key } from "#/__generated__/iam/AuditLogRetentionForm_organization.graphql";
import type { AuditLogRetentionFormPreviewQuery } from "#/__generated__/iam/AuditLogRetentionFormPreviewQuery.graphql";
import type { AuditLogRetentionFormUpdateMutation } from "#/__generated__/iam/AuditLogRetentionFormUpdateMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";

import {
  choiceFromRetention,
  CUSTOM_CHOICE,
  requestFromChoice,
  RETENTION_PRESET_DAYS,
  sameRequest,
} from "../_lib/retentionChoice";

import { auditLogRetentionForm } from "./variants";

const RETENTION_NS = "iam/organizations/audit-log/retention";
const PREVIEW_DELAY_MS = 300;
const DAYS_PER_YEAR = 365;

const organizationFragment = graphql`
  fragment AuditLogRetentionForm_organization on Organization {
    id
    canUpdateAuditLogRetention: permission(action: "iam:audit-log-retention:update")
    auditLogRetention {
      mode
      retentionDays
      effectiveRetentionDays
      serverDefaultRetentionDays
      maxRetentionDays
      minRetentionDays
      maxSelectableRetentionDays
      cutoff
      expiredEntryCount
      lastPurge {
        ranAt
        cutoff
        deletedCount
      }
      updatedAt
      updatedBy {
        fullName
      }
    }
  }
`;

const previewQuery = graphql`
  query AuditLogRetentionFormPreviewQuery(
    $organizationId: ID!
    $mode: AuditLogRetentionMode!
    $retentionDays: Int
  ) {
    organization: node(id: $organizationId) {
      ... on Organization {
        auditLogRetentionPreview(mode: $mode, retentionDays: $retentionDays) {
          cutoff
          entryCount
        }
      }
    }
  }
`;

const updateMutation = graphql`
  mutation AuditLogRetentionFormUpdateMutation(
    $input: UpdateAuditLogRetentionInput!
  ) {
    updateAuditLogRetention(input: $input) {
      organization {
        id
        ...AuditLogRetentionForm_organization
      }
    }
  }
`;

// The preview of one request. failed is set when it could not be loaded,
// in which case saving asks for confirmation without a count.
interface Preview {
  key: string;
  failed: boolean;
  cutoff: string | null;
  entryCount: number;
}

interface AuditLogRetentionFormProps {
  organizationKey: AuditLogRetentionForm_organization$key;
}

export function AuditLogRetentionForm({ organizationKey }: AuditLogRetentionFormProps) {
  const { t, i18n } = useTranslation(RETENTION_NS);
  const environment = useRelayEnvironment();
  const organization = useFragment(organizationFragment, organizationKey);
  const retention = organization.auditLogRetention;
  const [initial] = useState(() => choiceFromRetention(retention.mode, retention.retentionDays));
  const [choice, setChoice] = useState(initial.choice);
  const [customDays, setCustomDays] = useState(initial.customDays);
  const [preview, setPreview] = useState<Preview | null>(null);
  const [confirmOpen, setConfirmOpen] = useState(false);
  // The dialog keeps the text it opened with: the preview resets once the
  // change is saved, while the dialog is still closing.
  const [confirmText, setConfirmText] = useState({ title: "", description: "" });
  const [updateRetention, isUpdating] = useMutation<AuditLogRetentionFormUpdateMutation>(
    updateMutation,
    {
      successMessage: t("form.messages.saved"),
      errorToast: t("form.errors.save"),
    },
  );
  const {
    root, heading, fields, choice: choiceSlot, days, facts, footer,
  } = auditLogRetentionForm();

  const min = retention.minRetentionDays;
  const max = retention.maxSelectableRetentionDays;
  const request = requestFromChoice(choice, customDays, min, max);
  const changed = !sameRequest(request, {
    mode: retention.mode,
    retentionDays: retention.retentionDays ?? null,
  });
  const requestMode = request?.mode ?? null;
  const requestDays = request?.retentionDays ?? null;
  const requestKey = request == null ? null : `${request.mode}:${request.retentionDays ?? ""}`;

  useEffect(() => {
    if (requestMode == null || requestKey == null || !changed) {
      return;
    }

    let active = true;
    const timer = setTimeout(() => {
      fetchQuery<AuditLogRetentionFormPreviewQuery>(
        environment,
        previewQuery,
        {
          organizationId: organization.id,
          mode: requestMode,
          retentionDays: requestDays,
        },
        { fetchPolicy: "network-only" },
      )
        .toPromise()
        .then((data) => {
          if (!active) {
            return;
          }

          const next = data?.organization?.auditLogRetentionPreview;
          setPreview({
            key: requestKey,
            failed: next == null,
            cutoff: next?.cutoff ?? null,
            entryCount: next?.entryCount ?? 0,
          });
        })
        .catch(() => {
          if (active) {
            setPreview({ key: requestKey, failed: true, cutoff: null, entryCount: 0 });
          }
        });
    }, PREVIEW_DELAY_MS);

    return () => {
      active = false;
      clearTimeout(timer);
    };
  }, [environment, organization.id, requestMode, requestDays, requestKey, changed]);

  const currentPreview = changed && preview != null && preview.key === requestKey ? preview : null;
  const previewPending = changed && request != null && currentPreview == null;
  const deletesMore = currentPreview != null
    && !currentPreview.failed
    && currentPreview.cutoff != null
    && currentPreview.entryCount > retention.expiredEntryCount;
  const needsConfirmation = deletesMore || currentPreview?.failed === true;
  const canSave = organization.canUpdateAuditLogRetention
    && changed
    && request != null
    && !previewPending
    && !isUpdating;
  const customDaysInvalid = choice === CUSTOM_CHOICE && customDays.trim() !== "" && request == null;

  const formatNumber = (value: number) => new Intl.NumberFormat(i18n.language).format(value);
  const formatDate = (value: string) => dateTimeFormat(i18n.language, value);

  function periodLabel(value: number) {
    if (value % DAYS_PER_YEAR === 0) {
      return t("form.period.years", { count: value / DAYS_PER_YEAR });
    }

    return t("form.period.days", { count: value, formatted: formatNumber(value) });
  }

  function choiceLabel(value: string) {
    switch (value) {
      case "SERVER_DEFAULT":
        return retention.serverDefaultRetentionDays == null
          ? t("form.choices.serverDefaultKeepAll")
          : t("form.choices.serverDefault", { period: periodLabel(retention.serverDefaultRetentionDays) });
      case "KEEP_ALL":
        return t("form.choices.keepAll");
      case CUSTOM_CHOICE:
        return t("form.choices.custom");
      default:
        return t("form.choices.deleteAfter", { period: periodLabel(Number(value)) });
    }
  }

  const choices = [
    "SERVER_DEFAULT",
    ...(retention.maxRetentionDays == null ? ["KEEP_ALL"] : []),
    ...RETENTION_PRESET_DAYS.filter(value => value >= min && value <= max).map(String),
    CUSTOM_CHOICE,
  ];

  const warning = deletesMore && currentPreview?.cutoff != null
    ? t("form.warning", {
        count: currentPreview.entryCount,
        formatted: formatNumber(currentPreview.entryCount),
        date: formatDate(currentPreview.cutoff),
      })
    : null;

  function save() {
    if (request == null) {
      return;
    }

    void updateRetention({
      variables: {
        input: {
          organizationId: organization.id,
          mode: request.mode,
          retentionDays: request.retentionDays,
        },
      },
    }).then(() => {
      setConfirmOpen(false);
    }).catch(() => {
      // useMutation already shows the error toast.
    });
  }

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!canSave) {
      return;
    }

    if (needsConfirmation) {
      setConfirmText({
        title: deletesMore && currentPreview != null
          ? t("form.confirm.title", {
              count: currentPreview.entryCount,
              formatted: formatNumber(currentPreview.entryCount),
            })
          : t("form.confirm.titleUnknown"),
        description: warning ?? t("form.confirm.descriptionUnknown"),
      });
      setConfirmOpen(true);

      return;
    }

    save();
  }

  return (
    <Card size={2}>
      <form className={root()} onSubmit={handleSubmit}>
        <div className={heading()}>
          <Heading level={2} size={4} weight="medium" highContrast>
            {t("form.title")}
          </Heading>
          <Text size={2} color="faint">
            {t("form.description")}
          </Text>
        </div>
        <div className={fields()}>
          <Field label={t("form.fields.choice")} className={choiceSlot()}>
            <Select
              value={choice}
              disabled={!organization.canUpdateAuditLogRetention || isUpdating}
              onValueChange={(value: string | null) => {
                if (value != null) {
                  setChoice(value);
                }
              }}
            >
              <SelectTrigger>
                {(value: string | null) => (value == null ? null : choiceLabel(value))}
              </SelectTrigger>
              <SelectPopup>
                {choices.map(value => (
                  <SelectItem key={value} value={value}>
                    {choiceLabel(value)}
                  </SelectItem>
                ))}
              </SelectPopup>
            </Select>
          </Field>
          {choice === CUSTOM_CHOICE && (
            <Field
              label={t("form.fields.days")}
              className={days()}
              error={customDaysInvalid ? t("form.errors.days", { min, max }) : undefined}
            >
              <TextField
                type="number"
                inputMode="numeric"
                min={min}
                max={max}
                step={1}
                value={customDays}
                disabled={!organization.canUpdateAuditLogRetention || isUpdating}
                onChange={event => setCustomDays(event.target.value)}
              />
            </Field>
          )}
        </div>
        {warning != null && (
          <Callout variant="soft" color="red" icon={<WarningIcon weight="fill" />}>
            {warning}
          </Callout>
        )}
        <div className={facts()}>
          <Text size={2}>
            {retention.effectiveRetentionDays == null
              ? t("form.facts.keepAll")
              : t("form.facts.window", { period: periodLabel(retention.effectiveRetentionDays) })}
          </Text>
          {retention.cutoff != null && (
            <Text size={2} color="faint">
              {retention.expiredEntryCount === 0
                ? t("form.facts.dueNone", { date: formatDate(retention.cutoff) })
                : t("form.facts.due", {
                    count: retention.expiredEntryCount,
                    formatted: formatNumber(retention.expiredEntryCount),
                    date: formatDate(retention.cutoff),
                  })}
            </Text>
          )}
          {retention.maxRetentionDays != null && (
            <Text size={2} color="faint">
              {t("form.facts.maximum", { period: periodLabel(retention.maxRetentionDays) })}
            </Text>
          )}
          {retention.lastPurge != null && (
            <Text size={2} color="faint">
              {t("form.facts.lastPurge", {
                count: retention.lastPurge.deletedCount,
                formatted: formatNumber(retention.lastPurge.deletedCount),
                date: formatDate(retention.lastPurge.ranAt),
                cutoff: formatDate(retention.lastPurge.cutoff),
              })}
            </Text>
          )}
          {retention.updatedAt != null && (
            <Text size={1} color="faint">
              {retention.updatedBy == null
                ? t("form.facts.changedAt", { date: formatDate(retention.updatedAt) })
                : t("form.facts.changedBy", {
                    date: formatDate(retention.updatedAt),
                    name: retention.updatedBy.fullName,
                  })}
            </Text>
          )}
        </div>
        <div className={footer()}>
          <Text size={1} color="faint">
            {organization.canUpdateAuditLogRetention
              ? t("form.footer.audited")
              : t("form.footer.ownersOnly")}
          </Text>
          {organization.canUpdateAuditLogRetention && (
            <Button
              type="submit"
              iconStart={<FloppyDiskIcon />}
              loading={isUpdating}
              disabled={!canSave}
            >
              {t("form.actions.save")}
            </Button>
          )}
        </div>
      </form>
      <ConfirmDialog
        open={confirmOpen}
        onOpenChange={setConfirmOpen}
        title={confirmText.title}
        description={confirmText.description}
        cancelLabel={t("form.confirm.cancel")}
        confirmLabel={t("form.confirm.confirm")}
        confirmIcon={<TrashIcon />}
        loading={isUpdating}
        onConfirm={save}
      />
    </Card>
  );
}
