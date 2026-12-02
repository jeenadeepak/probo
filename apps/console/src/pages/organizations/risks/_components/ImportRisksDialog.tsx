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
  Breadcrumb,
  Button,
  Dialog,
  DialogContent,
  DialogFooter,
  Dropzone,
  Label,
  Option,
  Select,
  useDialogRef,
} from "@probo/ui";
import useToast from "@probo/ui/src/v2/Toaster/useToast";
import { parse } from "papaparse";
import { type ReactNode, useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql } from "relay-runtime";

import type { ImportRisksDialogMutation } from "#/__generated__/core/ImportRisksDialogMutation.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { useMutation } from "#/lib/relay/useMutation";

import {
  buildImportRows,
  type ColumnMapping,
  guessColumnMapping,
  importFields,
  type ImportSheet,
  maxImportRows,
  readSheet,
  requiredImportFields,
} from "../_lib/riskImport";

const importRisksMutation = graphql`
  mutation ImportRisksDialogMutation($input: ImportRisksInput!) {
    importRisks(input: $input) {
      riskEdges {
        node {
          id
        }
      }
      errors {
        row
        field
        code
        message
      }
    }
  }
`;

type ImportFile = {
  name: string;
  sheet: ImportSheet;
};

type RowError = {
  row: number;
  field: string;
  code: string;
  message: string;
};

const notImported = "none";

const translatedCodes = ["REQUIRED", "TOO_LONG", "INVALID_FORMAT"];

function readCSV(file: File): Promise<string[][]> {
  return new Promise((resolve, reject) => {
    parse<string[]>(file, {
      skipEmptyLines: false,
      complete: results => resolve(results.data),
      error: reject,
    });
  });
}

type Props = {
  trigger: ReactNode;
  onImported: () => void;
};

export function ImportRisksDialog({ trigger, onImported }: Props) {
  const { t } = useTranslation();
  const organizationId = useOrganizationId();
  const dialogRef = useDialogRef();
  const toast = useToast();

  const [file, setFile] = useState<ImportFile | null>(null);
  const [fileError, setFileError] = useState<string | null>(null);
  const [mapping, setMapping] = useState<ColumnMapping | null>(null);
  const [rowErrors, setRowErrors] = useState<RowError[]>([]);
  const [checkedRows, setCheckedRows] = useState<number | null>(null);

  const [importRisks, isImporting]
    = useMutation<ImportRisksDialogMutation>(importRisksMutation);

  const reset = () => {
    setFile(null);
    setFileError(null);
    setMapping(null);
    setRowErrors([]);
    setCheckedRows(null);
  };

  const onDrop = async (files: File[]) => {
    const [selected] = files;
    if (!selected) {
      return;
    }

    reset();

    try {
      const sheet = readSheet(await readCSV(selected));

      if (sheet.rows.length === 0) {
        setFileError(t("importRisksDialog.errors.empty"));
        return;
      }

      setFile({ name: selected.name, sheet });
      setMapping(guessColumnMapping(sheet.headers));
    } catch {
      setFileError(t("importRisksDialog.errors.read"));
    }
  };

  const changeMapping = (field: (typeof importFields)[number], value: string) => {
    if (!mapping) {
      return;
    }

    setMapping({ ...mapping, [field]: value === notImported ? null : Number(value) });
    setRowErrors([]);
    setCheckedRows(null);
  };

  const rowCount = file?.sheet.rows.length ?? 0;
  const tooManyRows = rowCount > maxImportRows;
  const missingFields = mapping
    ? requiredImportFields.filter(field => mapping[field] === null)
    : [];
  const canSubmit = file !== null && mapping !== null && missingFields.length === 0
    && !tooManyRows && !isImporting;

  const submit = async (dryRun: boolean) => {
    if (!file || !mapping) {
      return;
    }

    try {
      const response = await importRisks(
        {
          variables: {
            input: {
              organizationId,
              risks: buildImportRows(file.sheet, mapping),
              dryRun,
            },
          },
        },
        { errorToast: t("importRisksDialog.errors.import") },
      );

      const errors = response.importRisks.errors.map(error => ({
        ...error,
        row: file.sheet.rows[error.row - 1]?.row ?? error.row,
      }));

      setRowErrors(errors);

      if (errors.length > 0) {
        setCheckedRows(null);
        return;
      }

      if (dryRun) {
        setCheckedRows(rowCount);
        return;
      }

      toast.add({
        title: t("importRisksDialog.messages.imported", {
          count: response.importRisks.riskEdges.length,
        }),
        type: "success",
      });
      dialogRef.current?.close();
      reset();
      onImported();
    } catch {
      // The error toast is shown by useMutation.
    }
  };

  const fieldLabel = (field: string) =>
    t(`importRisksDialog.fields.${field}`, { defaultValue: field });

  const errorMessage = (error: RowError) =>
    translatedCodes.includes(error.code)
      ? t(`importRisksDialog.codes.${error.code}`)
      : error.message;

  return (
    <Dialog
      ref={dialogRef}
      trigger={trigger}
      onClose={reset}
      title={(
        <Breadcrumb
          items={[t("formRiskDialog.breadcrumb.risks"), t("importRisksDialog.title")]}
        />
      )}
    >
      <DialogContent className="space-y-6 py-8 px-12">
        <p className="text-txt-secondary">{t("importRisksDialog.description")}</p>

        {file
          ? (
              <div className="flex items-center justify-between gap-4">
                <p className="text-txt-primary font-medium">
                  {t("importRisksDialog.fileSummary", { name: file.name, count: rowCount })}
                </p>
                <Button variant="secondary" onClick={reset} disabled={isImporting}>
                  {t("importRisksDialog.actions.changeFile")}
                </Button>
              </div>
            )
          : (
              <Dropzone
                description={t("importRisksDialog.dropzone")}
                isUploading={false}
                accept={{ "text/csv": [".csv"] }}
                maxSize={10}
                onDrop={files => void onDrop(files)}
              />
            )}

        {fileError && <p className="text-txt-danger">{fileError}</p>}

        {file && mapping && (
          <div className="space-y-3">
            <Label>{t("importRisksDialog.mapping")}</Label>
            <div className="grid grid-cols-2 gap-x-6 gap-y-3">
              {importFields.map(field => (
                <div key={field} className="space-y-1">
                  <Label htmlFor={`import-column-${field}`}>
                    {fieldLabel(field)}
                    {requiredImportFields.includes(field) && " *"}
                  </Label>
                  <Select
                    id={`import-column-${field}`}
                    value={mapping[field] === null ? notImported : String(mapping[field])}
                    onValueChange={value => changeMapping(field, value)}
                    disabled={isImporting}
                  >
                    <Option value={notImported}>
                      {t("importRisksDialog.notImported")}
                    </Option>
                    {file.sheet.headers.map((header, index) => (
                      <Option key={index} value={String(index)}>
                        {header || t("importRisksDialog.unnamedColumn", { index: index + 1 })}
                      </Option>
                    ))}
                  </Select>
                </div>
              ))}
            </div>
          </div>
        )}

        {missingFields.length > 0 && (
          <p className="text-txt-danger">
            {t("importRisksDialog.errors.missingColumns", {
              fields: missingFields.map(fieldLabel).join(", "),
            })}
          </p>
        )}

        {tooManyRows && (
          <p className="text-txt-danger">
            {t("importRisksDialog.errors.tooManyRows", { count: rowCount, max: maxImportRows })}
          </p>
        )}

        {rowErrors.length > 0 && (
          <div className="space-y-2">
            <p className="text-txt-danger font-medium">
              {t("importRisksDialog.errors.invalidRows", { count: new Set(rowErrors.map(error => error.row)).size })}
            </p>
            <ul className="max-h-60 overflow-y-auto space-y-1">
              {rowErrors.map(error => (
                <li key={`${error.row}-${error.field}`}>
                  {t("importRisksDialog.rowError", {
                    row: error.row,
                    field: fieldLabel(error.field),
                    message: errorMessage(error),
                  })}
                </li>
              ))}
            </ul>
          </div>
        )}

        {checkedRows !== null && (
          <p className="text-txt-success font-medium">
            {t("importRisksDialog.messages.checked", { count: checkedRows })}
          </p>
        )}
      </DialogContent>
      <DialogFooter>
        <Button
          variant="secondary"
          disabled={!canSubmit}
          onClick={() => void submit(true)}
        >
          {t("importRisksDialog.actions.check")}
        </Button>
        <Button disabled={!canSubmit} onClick={() => void submit(false)}>
          {file
            ? t("importRisksDialog.actions.import", { count: rowCount })
            : t("risksPage.actions.import")}
        </Button>
      </DialogFooter>
    </Dialog>
  );
}
