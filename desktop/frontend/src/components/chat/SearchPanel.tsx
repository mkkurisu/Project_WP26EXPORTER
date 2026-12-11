import { useCallback, useEffect, useState } from "react";
import { api, errorText } from "../../api/desktopClient";
import type { SearchHit } from "../../api/types";
import { useI18n } from "../../i18n";
import { formatDateKey, formatTime, snippetParts } from "./format";

const PAGE = 30;

interface Props {
  chatId: string;
  onJump: (seqId: number) => void;
  onError: (msg: string) => void;
}

export function SearchPanel({ chatId, onJump, onError }: Props) {
  const { t, locale } = useI18n();
  const [query, setQuery] = useState("");
  const [items, setItems] = useState<SearchHit[]>([]);
  const [total, setTotal] = useState(0);
  const [hasMore, setHasMore] = useState(false);
  const [loading, setLoading] = useState(false);
  const [submitted, setSubmitted] = useState("");

  useEffect(() => {
    setItems([]);
    setTotal(0);
    setHasMore(false);
    setSubmitted("");
  }, [chatId]);

  const runSearch = useCallback(
    async (q: string, offset: number, append: boolean) => {
      const trimmed = q.trim();
      if (!trimmed) return;
      setLoading(true);
      try {
        const res = await api.SearchMessages(chatId, trimmed, PAGE, offset);
        const hits = res.items ?? [];
        setItems((prev) => (append ? [...prev, ...hits] : hits));
        setTotal(res.total);
        setHasMore(res.has_more);
        setSubmitted(trimmed);
      } catch (err) {
        onError(errorText(err));
      } finally {
        setLoading(false);
      }
    },
    [chatId, onError],
  );

  const nf = new Intl.NumberFormat(locale);

  return (
    <div className="panel">
      <form
        className="search-form"
        onSubmit={(e) => {
          e.preventDefault();
          void runSearch(query, 0, false);
        }}
      >
        <input
          type="search"
          className="input"
          placeholder={t("search.placeholder")}
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          autoFocus
        />
        <button type="submit" className="btn btn-primary" disabled={loading || !query.trim()}>
          {t("header.search")}
        </button>
      </form>

      {submitted && (
        <div className="panel-meta">{t("search.total", { count: nf.format(total) })}</div>
      )}

      {submitted && !loading && items.length === 0 && (
        <div className="panel-empty">{t("search.noResults")}</div>
      )}

      <ul className="hit-list">
        {items.map((h) => (
          <li key={h.message.id}>
            <button type="button" className="hit-item" onClick={() => onJump(h.message.seq_id)}>
              <div className="hit-head">
                <span className="hit-sender">{h.message.sender_name ?? ""}</span>
                <span className="hit-date">
                  {formatDateKey(h.message.date_key, locale)} · {formatTime(h.message.timestamp_ms, locale)}
                </span>
              </div>
              <p className="hit-snippet">
                {snippetParts(h.snippet || h.message.body).map((p, i) =>
                  p.hit ? <mark key={i}>{p.text}</mark> : <span key={i}>{p.text}</span>,
                )}
              </p>
            </button>
          </li>
        ))}
      </ul>

      {hasMore && (
        <button
          type="button"
          className="btn panel-more"
          disabled={loading}
          onClick={() => void runSearch(submitted, items.length, true)}
        >
          {t("common.loadMore")}
        </button>
      )}
    </div>
  );
}
