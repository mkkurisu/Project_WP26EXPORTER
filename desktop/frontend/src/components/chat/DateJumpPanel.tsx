import { useEffect, useMemo, useState } from "react";
import { ChevronLeft, ChevronRight } from "lucide-react";
import { api, errorText } from "../../api/desktopClient";
import type { DateCount } from "../../api/types";
import { useI18n } from "../../i18n";

interface Props {
  chatId: string;
  onJump: (seqId: number) => void;
  onError: (msg: string) => void;
}

function monthKey(y: number, m: number): string {
  return `${y}-${String(m + 1).padStart(2, "0")}`;
}

export function DateJumpPanel({ chatId, onJump, onError }: Props) {
  const { t, locale } = useI18n();
  const [dates, setDates] = useState<DateCount[]>([]);
  const [loading, setLoading] = useState(true);
  const [cursor, setCursor] = useState<{ y: number; m: number } | null>(null);

  useEffect(() => {
    let alive = true;
    setLoading(true);
    api
      .ListAvailableDates(chatId)
      .then((res) => {
        if (!alive) return;
        const list = res ?? [];
        setDates(list);
        const last = list[list.length - 1];
        if (last) {
          const [y, m] = last.date_key.split("-").map(Number);
          if (y && m) setCursor({ y, m: m - 1 });
        }
      })
      .catch((err: unknown) => alive && onError(errorText(err)))
      .finally(() => alive && setLoading(false));
    return () => {
      alive = false;
    };
  }, [chatId, onError]);

  const byDate = useMemo(() => new Map(dates.map((d) => [d.date_key, d])), [dates]);

  const weekdays = useMemo(() => {
    const f = new Intl.DateTimeFormat(locale, { weekday: "short", timeZone: "UTC" });
    // 2024-01-01 is Monday
    return Array.from({ length: 7 }, (_, i) => f.format(Date.UTC(2024, 0, 1 + i)));
  }, [locale]);

  if (loading) return <div className="panel-empty">{t("common.loading")}</div>;
  if (!cursor || dates.length === 0) return <div className="panel-empty">{t("date.noDates")}</div>;

  const { y, m } = cursor;
  const firstDay = (new Date(Date.UTC(y, m, 1)).getUTCDay() + 6) % 7; // Mon=0..Sun=6
  const daysInMonth = new Date(Date.UTC(y, m + 1, 0)).getUTCDate();
  const title = new Intl.DateTimeFormat(locale, { month: "long", year: "numeric", timeZone: "UTC" }).format(
    Date.UTC(y, m, 1),
  );
  const prefix = monthKey(y, m);

  const shiftMonth = (delta: number) => {
    const d = new Date(Date.UTC(y, m + delta, 1));
    setCursor({ y: d.getUTCFullYear(), m: d.getUTCMonth() });
  };

  return (
    <div className="panel">
      <div className="cal-nav">
        <button type="button" className="icon-btn" aria-label={t("date.prevMonth")} onClick={() => shiftMonth(-1)}>
          <ChevronLeft size={16} />
        </button>
        <strong className="cal-title">{title}</strong>
        <button type="button" className="icon-btn" aria-label={t("date.nextMonth")} onClick={() => shiftMonth(1)}>
          <ChevronRight size={16} />
        </button>
      </div>

      <div className="cal-grid">
        {weekdays.map((w) => (
          <div key={w} className="cal-wd">{w}</div>
        ))}
        {Array.from({ length: firstDay }, (_, i) => (
          <div key={`e-${i}`} />
        ))}
        {Array.from({ length: daysInMonth }, (_, i) => {
          const day = i + 1;
          const key = `${prefix}-${String(day).padStart(2, "0")}`;
          const info = byDate.get(key);
          return (
            <button
              key={key}
              type="button"
              disabled={!info}
              className={`cal-day ${info ? "has-data" : ""}`}
              title={info ? t("date.dayCount", { count: info.count }) : undefined}
              onClick={() => info && onJump(info.first_seq_id)}
            >
              {day}
            </button>
          );
        })}
      </div>
    </div>
  );
}
