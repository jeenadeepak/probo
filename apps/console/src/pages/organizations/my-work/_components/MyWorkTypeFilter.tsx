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

import { Select } from "@probo/ui/src/v2/Select/Select";
import { SelectItem } from "@probo/ui/src/v2/Select/SelectItem";
import { SelectPopup } from "@probo/ui/src/v2/Select/SelectPopup";
import { SelectTrigger } from "@probo/ui/src/v2/Select/SelectTrigger";
import { useTranslation } from "react-i18next";

import {
  isUpcomingItemType,
  upcomingItemTypeKey,
  upcomingItemTypes,
} from "../_lib/upcomingItemTypes";
import { useMyWorkFilters } from "../_lib/useMyWorkFilters";

export function MyWorkTypeFilter() {
  const { t } = useTranslation("organizations/my-work");
  const { types, setTypes } = useMyWorkFilters();

  function label(values: readonly string[]) {
    if (values.length === 0) {
      return t("filters.allTypes");
    }

    if (values.length === 1) {
      return t(`types.${upcomingItemTypeKey(values[0] ?? "")}`);
    }

    return t("filters.selectedTypes", { count: values.length });
  }

  return (
    <Select
      multiple
      value={types}
      onValueChange={(value) => {
        setTypes(value.filter(isUpcomingItemType));
      }}
    >
      <SelectTrigger
        size={2}
        placeholder={t("filters.allTypes")}
        aria-label={t("filters.types")}
      >
        {(value: readonly string[]) => label(value)}
      </SelectTrigger>
      <SelectPopup align="end">
        {upcomingItemTypes.map(type => (
          <SelectItem key={type} value={type}>
            {t(`types.${upcomingItemTypeKey(type)}`)}
          </SelectItem>
        ))}
      </SelectPopup>
    </Select>
  );
}
