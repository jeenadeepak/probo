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

import { CaretLeftIcon, CaretRightIcon } from "@phosphor-icons/react";
import { toDateInput, todayAsDateInput } from "@probo/helpers";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { IconButton } from "@probo/ui/src/v2/IconButton/IconButton";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useTranslation } from "react-i18next";
import { useFragment } from "react-relay";
import { graphql } from "relay-runtime";

import type { UpcomingItemCalendar_upcomingItems$data, UpcomingItemCalendar_upcomingItems$key } from "#/__generated__/core/UpcomingItemCalendar_upcomingItems.graphql";

import { addMonths, monthOfDay, monthWeeks } from "../../_lib/calendarMonth";
import { useMyWorkFilters } from "../../_lib/useMyWorkFilters";
import { upcomingItemCalendar } from "../variants";

import { UpcomingItemCalendarItem } from "./UpcomingItemCalendarItem";

const upcomingItemCalendarFragment = graphql`
  fragment UpcomingItemCalendar_upcomingItems on UpcomingItemList {
    items {
      type
      date
      record {
        id
      }
      ...UpcomingItemCalendarItem_upcomingItem
    }
  }
`;

type CalendarItem = UpcomingItemCalendar_upcomingItems$data["items"][number];

interface UpcomingItemCalendarProps {
  upcomingItemsKey: UpcomingItemCalendar_upcomingItems$key;
}

export function UpcomingItemCalendar({ upcomingItemsKey }: UpcomingItemCalendarProps) {
  const { i18n, t } = useTranslation("organizations/my-work");
  const { month, setMonth } = useMyWorkFilters();
  const { items } = useFragment(upcomingItemCalendarFragment, upcomingItemsKey);
  const today = todayAsDateInput();
  const weeks = monthWeeks(month);
  const itemsByDay = new Map<string, CalendarItem[]>();

  for (const item of items) {
    const day = toDateInput(item.date);
    itemsByDay.set(day, [...(itemsByDay.get(day) ?? []), item]);
  }

  const monthLabel = utcFormatter(i18n.language, { month: "long", year: "numeric" })
    .format(utcDate(`${month}-01`));
  const weekdayLabel = utcFormatter(i18n.language, { weekday: "short" });
  const weekdayName = utcFormatter(i18n.language, { weekday: "long" });
  const dayLabel = utcFormatter(i18n.language, { day: "numeric" });

  const {
    root,
    header,
    navigation,
    grid,
    caption,
    weekday,
    items: itemsSlot,
  } = upcomingItemCalendar();

  return (
    <div className={root()}>
      <div className={header()}>
        <Heading level={2} size={4} weight="medium" highContrast>
          {monthLabel}
        </Heading>
        <div className={navigation()}>
          <IconButton
            variant="soft"
            color="neutral"
            aria-label={t("calendar.previous")}
            onClick={() => setMonth(addMonths(month, -1))}
          >
            <CaretLeftIcon />
          </IconButton>
          <Button variant="soft" color="neutral" onClick={() => setMonth(monthOfDay(today))}>
            {t("calendar.today")}
          </Button>
          <IconButton
            variant="soft"
            color="neutral"
            aria-label={t("calendar.next")}
            onClick={() => setMonth(addMonths(month, 1))}
          >
            <CaretRightIcon />
          </IconButton>
        </div>
      </div>
      <table className={grid()}>
        <caption className={caption()}>{monthLabel}</caption>
        <thead>
          <tr>
            {weeks[0].map(day => (
              <th
                key={day}
                scope="col"
                abbr={weekdayName.format(utcDate(day))}
                className={weekday()}
              >
                <Text size={1} color="faint">{weekdayLabel.format(utcDate(day))}</Text>
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {weeks.map(week => (
            <tr key={week[0]}>
              {week.map((day) => {
                const isToday = day === today;
                const { day: daySlot, dayNumber } = upcomingItemCalendar({
                  outside: monthOfDay(day) !== month,
                  today: isToday,
                });
                const dayItems = itemsByDay.get(day) ?? [];

                return (
                  <td key={day} className={daySlot()}>
                    <div className={dayNumber()}>
                      <Text
                        size={1}
                        color={isToday ? "indigo" : "neutral"}
                        highContrast={isToday}
                        weight={isToday ? "bold" : "regular"}
                      >
                        {dayLabel.format(utcDate(day))}
                      </Text>
                    </div>
                    {dayItems.length > 0 && (
                      <ul className={itemsSlot()}>
                        {dayItems.map((item, index) => (
                          <li key={`${item.type}:${item.record.id}:${index}`}>
                            <UpcomingItemCalendarItem upcomingItemKey={item} />
                          </li>
                        ))}
                      </ul>
                    )}
                  </td>
                );
              })}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

function utcDate(day: string): Date {
  return new Date(`${day}T00:00:00Z`);
}

// Days are UTC days, so they are formatted in UTC to keep their date.
function utcFormatter(language: string, options: Intl.DateTimeFormatOptions) {
  return new Intl.DateTimeFormat(language, { ...options, timeZone: "UTC" });
}
