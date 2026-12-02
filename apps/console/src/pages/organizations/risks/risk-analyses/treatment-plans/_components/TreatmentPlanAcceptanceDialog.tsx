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

import { formatDatetime, todayAsDateInput } from "@probo/helpers";
import {
  Breadcrumb,
  Button,
  Dialog,
  DialogContent,
  DialogFooter,
  Field,
  Input,
  Textarea,
  type useDialogRef,
} from "@probo/ui";
import { useForm } from "react-hook-form";
import { useTranslation } from "react-i18next";
import { graphql } from "react-relay";

import type { TreatmentPlanAcceptanceDialogMutation } from "#/__generated__/core/TreatmentPlanAcceptanceDialogMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";

const recordAcceptanceMutation = graphql`
  mutation TreatmentPlanAcceptanceDialogMutation(
    $input: RecordTreatmentPlanAcceptanceInput!
  ) {
    recordTreatmentPlanAcceptance(input: $input) {
      treatmentPlan {
        id
        acceptance {
          approver {
            fullName
          }
          justification
          conditions
          acceptedAt
          expiresAt
        }
      }
    }
  }
`;

type FormData = {
  justification: string;
  conditions: string;
  expiresAt: string;
};

interface TreatmentPlanAcceptanceDialogProps {
  treatmentPlanId: string;
  dialogRef: ReturnType<typeof useDialogRef>;
}

export function TreatmentPlanAcceptanceDialog({
  treatmentPlanId,
  dialogRef,
}: TreatmentPlanAcceptanceDialogProps) {
  const { t } = useTranslation();
  const [recordAcceptance, isRecording]
    = useMutation<TreatmentPlanAcceptanceDialogMutation>(recordAcceptanceMutation);
  const { register, handleSubmit, reset, formState } = useForm<FormData>({
    defaultValues: {
      justification: "",
      conditions: "",
      expiresAt: "",
    },
  });

  const onSubmit = async (data: FormData) => {
    try {
      await recordAcceptance({
        variables: {
          input: {
            treatmentPlanId,
            justification: data.justification,
            conditions: data.conditions.trim() === "" ? null : data.conditions,
            expiresAt: formatDatetime(data.expiresAt) ?? null,
          },
        },
      });
      reset();
      dialogRef.current?.close();
    } catch {
      // Error toast is handled by useMutation.
    }
  };

  return (
    <Dialog
      ref={dialogRef}
      title={(
        <Breadcrumb
          items={[
            t("treatmentPlanAcceptanceDialog.breadcrumb.treatmentPlans"),
            t("treatmentPlanAcceptanceDialog.title"),
          ]}
        />
      )}
    >
      <form onSubmit={e => void handleSubmit(onSubmit)(e)}>
        <DialogContent padded className="space-y-4">
          <p className="text-sm text-txt-secondary">
            {t("treatmentPlanAcceptanceDialog.description")}
          </p>
          <Field
            label={t("treatmentPlanAcceptanceDialog.fields.justification")}
            error={formState.errors.justification?.message}
          >
            <Textarea
              {...register("justification", {
                required: t("treatmentPlanAcceptanceDialog.validation.justificationRequired"),
              })}
            />
          </Field>
          <Field label={t("treatmentPlanAcceptanceDialog.fields.conditions")}>
            <Textarea {...register("conditions")} />
          </Field>
          <Field
            label={t("treatmentPlanAcceptanceDialog.fields.expiresAt")}
            help={t("treatmentPlanAcceptanceDialog.help.expiresAt")}
            error={formState.errors.expiresAt?.message}
          >
            <Input
              {...register("expiresAt", {
                validate: value =>
                  value === ""
                  || value > todayAsDateInput()
                  || t("treatmentPlanAcceptanceDialog.validation.expiresAtNotFuture"),
              })}
              type="date"
            />
          </Field>
        </DialogContent>
        <DialogFooter>
          <Button type="submit" disabled={isRecording}>
            {t("treatmentPlanAcceptanceDialog.actions.record")}
          </Button>
        </DialogFooter>
      </form>
    </Dialog>
  );
}
