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

import { Form } from "@base-ui/react/form";
import { CircleIcon, RadioButtonIcon } from "@phosphor-icons/react";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Callout } from "@probo/ui/src/v2/Callout/Callout";
import { Card } from "@probo/ui/src/v2/Card/Card";
import { Field } from "@probo/ui/src/v2/form/Field";
import { TextField } from "@probo/ui/src/v2/form/TextField";
import { SegmentedControl } from "@probo/ui/src/v2/SegmentedControl/SegmentedControl";
import { SegmentedControlItem } from "@probo/ui/src/v2/SegmentedControl/SegmentedControlItem";
import { Switch } from "@probo/ui/src/v2/Switch/Switch";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { ApprovalSettingsForm_organization$key } from "#/__generated__/core/ApprovalSettingsForm_organization.graphql";

import { useUpdateApprovalSettings } from "../_lib/useUpdateApprovalSettings";
import { approvalSettingsForm } from "../variants";

// Bounds the API accepts for the minimum number of approvers.
const MINIMUM_APPROVERS_MIN = 1;
const MINIMUM_APPROVERS_MAX = 100;

const MAJOR_VERSIONS = "majorVersions";
const EVERY_VERSION = "everyVersion";

const approvalSettingsFormFragment = graphql`
  fragment ApprovalSettingsForm_organization on Organization {
    id
    canUpdate: permission(action: "core:document-approval-settings:update")
    documentApprovalSettings {
      blockSelfApproval
      requireApproval
      minimumApprovers
    }
  }
`;

interface ApprovalSettingsFormProps {
  organizationKey: ApprovalSettingsForm_organization$key;
}

// Members who cannot change the rules see them read-only.
export function ApprovalSettingsForm({ organizationKey }: ApprovalSettingsFormProps) {
  const { t } = useTranslation("organizations/settings/approvals");
  const organization = useFragment(approvalSettingsFormFragment, organizationKey);
  const saved = organization.documentApprovalSettings;
  const [blockSelfApproval, setBlockSelfApproval] = useState(saved.blockSelfApproval);
  const [requireApproval, setRequireApproval] = useState(saved.requireApproval);
  const [minimumApprovers, setMinimumApprovers] = useState(String(saved.minimumApprovers));
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [updateApprovalSettings, isUpdating] = useUpdateApprovalSettings();
  const whoCanApproveId = useId();
  const blockSelfApprovalLabelId = useId();
  const blockSelfApprovalDescriptionId = useId();
  const whenRequiredId = useId();
  const approversId = useId();
  const minimumApproversDescriptionId = useId();
  const {
    form,
    section,
    intro,
    toggle,
    toggleCopy,
    choices,
    indicator,
    choice,
    field,
    number,
    actions,
  } = approvalSettingsForm();

  const { canUpdate } = organization;
  const disabled = !canUpdate || isUpdating;
  const minimum = Number(minimumApprovers.trim());
  const dirty = blockSelfApproval !== saved.blockSelfApproval
    || requireApproval !== saved.requireApproval
    || minimumApprovers.trim() === ""
    || minimum !== saved.minimumApprovers;

  function handleCancel() {
    setBlockSelfApproval(saved.blockSelfApproval);
    setRequireApproval(saved.requireApproval);
    setMinimumApprovers(String(saved.minimumApprovers));
    setErrors({});
  }

  function handleSubmit() {
    if (
      minimumApprovers.trim() === ""
      || !Number.isInteger(minimum)
      || minimum < MINIMUM_APPROVERS_MIN
      || minimum > MINIMUM_APPROVERS_MAX
    ) {
      setErrors({ minimumApprovers: t("approvers.minimumApprovers.invalid") });
      return;
    }

    void updateApprovalSettings({
      variables: {
        input: {
          organizationId: organization.id,
          ...(blockSelfApproval !== saved.blockSelfApproval ? { blockSelfApproval } : {}),
          ...(requireApproval !== saved.requireApproval ? { requireApproval } : {}),
          ...(minimum !== saved.minimumApprovers ? { minimumApprovers: minimum } : {}),
        },
      },
    }).then(
      () => {
        setMinimumApprovers(String(minimum));
        setErrors({});
      },
      () => {
        // Error toast is already shown by useMutation.
      },
    );
  }

  function choiceIndicator(selected: boolean) {
    return selected
      ? <RadioButtonIcon weight="fill" className={indicator()} aria-hidden />
      : <CircleIcon className={indicator()} aria-hidden />;
  }

  return (
    <Form className={form()} errors={errors} onFormSubmit={handleSubmit}>
      {!canUpdate && (
        <Callout color="sky">{t("readOnly")}</Callout>
      )}
      <section className={section()} aria-labelledby={whoCanApproveId}>
        <div className={intro()}>
          <Heading id={whoCanApproveId} level={2} size={4} weight="medium" highContrast>
            {t("whoCanApprove.title")}
          </Heading>
          <Text size={2} color="neutral">
            {t("whoCanApprove.description")}
          </Text>
        </div>
        <Card size={2} variant="soft">
          <div className={toggle()}>
            <Switch
              checked={blockSelfApproval}
              disabled={disabled}
              aria-labelledby={blockSelfApprovalLabelId}
              aria-describedby={blockSelfApprovalDescriptionId}
              onCheckedChange={checked => setBlockSelfApproval(checked)}
            />
            <div className={toggleCopy()}>
              <Text id={blockSelfApprovalLabelId} size={2} weight="medium" highContrast>
                {t("whoCanApprove.blockSelfApproval.label")}
              </Text>
              <Text id={blockSelfApprovalDescriptionId} size={1} color="neutral">
                {t("whoCanApprove.blockSelfApproval.description")}
              </Text>
            </div>
          </div>
        </Card>
      </section>
      <section className={section()} aria-labelledby={whenRequiredId}>
        <div className={intro()}>
          <Heading id={whenRequiredId} level={2} size={4} weight="medium" highContrast>
            {t("whenRequired.title")}
          </Heading>
          <Text size={2} color="neutral">
            {t("whenRequired.description")}
          </Text>
        </div>
        <Card size={2} variant="soft">
          <SegmentedControl
            size={2}
            className={choices()}
            value={requireApproval ? EVERY_VERSION : MAJOR_VERSIONS}
            disabled={disabled}
            aria-labelledby={whenRequiredId}
            onValueChange={value => setRequireApproval(value === EVERY_VERSION)}
          >
            <SegmentedControlItem value={MAJOR_VERSIONS}>
              {choiceIndicator(!requireApproval)}
              <span className={choice()}>
                <Text size={2} weight="medium" highContrast>
                  {t("whenRequired.majorVersions.label")}
                </Text>
                <Text size={1} color="neutral">
                  {t("whenRequired.majorVersions.description")}
                </Text>
              </span>
            </SegmentedControlItem>
            <SegmentedControlItem value={EVERY_VERSION}>
              {choiceIndicator(requireApproval)}
              <span className={choice()}>
                <Text size={2} weight="medium" highContrast>
                  {t("whenRequired.everyVersion.label")}
                </Text>
                <Text size={1} color="neutral">
                  {t("whenRequired.everyVersion.description")}
                </Text>
              </span>
            </SegmentedControlItem>
          </SegmentedControl>
        </Card>
      </section>
      <section className={section()} aria-labelledby={approversId}>
        <div className={intro()}>
          <Heading id={approversId} level={2} size={4} weight="medium" highContrast>
            {t("approvers.title")}
          </Heading>
          <Text size={2} color="neutral">
            {t("approvers.description")}
          </Text>
        </div>
        <Card size={2} variant="soft">
          <div className={field()}>
            <Field
              label={t("approvers.minimumApprovers.label")}
              error={errors.minimumApprovers}
            >
              <TextField
                name="minimumApprovers"
                type="number"
                inputMode="numeric"
                required
                min={MINIMUM_APPROVERS_MIN}
                max={MINIMUM_APPROVERS_MAX}
                step={1}
                className={number()}
                value={minimumApprovers}
                disabled={disabled}
                aria-describedby={minimumApproversDescriptionId}
                onValueChange={(value) => {
                  setMinimumApprovers(value);
                  setErrors({});
                }}
              />
            </Field>
            <Text id={minimumApproversDescriptionId} size={1} color="faint">
              {t("approvers.minimumApprovers.description")}
            </Text>
          </div>
        </Card>
      </section>
      {canUpdate && (
        <div className={actions()}>
          <Button
            variant="soft"
            color="neutral"
            disabled={!dirty || isUpdating}
            onClick={handleCancel}
          >
            {t("actions.cancel")}
          </Button>
          <Button
            type="submit"
            variant="solid"
            color="neutral"
            highContrast
            loading={isUpdating}
            disabled={!dirty}
          >
            {t("actions.save")}
          </Button>
        </div>
      )}
    </Form>
  );
}
