import { useCallback, useEffect, useLayoutEffect, useRef } from "react";
import { ArrowDown, ArrowUp } from "lucide-react";
import type { MessageRecord } from "../../api/types";
import { useI18n } from "../../i18n";
import type { Anchor, FeedState } from "../../hooks/useMessageFeed";
import { formatDateKey } from "./format";
import { MessageBubble } from "./MessageBubble";

interface Props {
  feed: FeedState;
  selfParticipantId: number | null;
  highlightSeq: number | null;
  onLoadOlder: (anchor: Anchor) => void;
  onLoadNewer: (anchor: Anchor) => void;
  onJumpEdge: (edge: "top" | "bottom") => void;
  onVisibleSeq: (seq: number) => void;
  onToggleStar: (msg: MessageRecord) => void;
  onOpenLightbox: (msg: MessageRecord) => void;
}

export function MessageFeed({
  feed,
  selfParticipantId,
  highlightSeq,
  onLoadOlder,
  onLoadNewer,
  onJumpEdge,
  onVisibleSeq,
  onToggleStar,
  onOpenLightbox,
}: Props) {
  const { t, locale } = useI18n();
  const listRef = useRef<HTMLDivElement | null>(null);
  const lastIntentId = useRef(0);

  const captureAnchor = useCallback((): Anchor => {
    const el = listRef.current;
    if (!el) return null;
    const rows = el.querySelectorAll<HTMLElement>("[data-seq]");
    const top = el.getBoundingClientRect().top;
    for (const r of rows) {
      const rect = r.getBoundingClientRect();
      if (rect.bottom > top + 8) {
        const seq = Number(r.dataset.seq);
        if (Number.isFinite(seq)) return { seq, offset: rect.top - top };
      }
    }
    return null;
  }, []);

  useLayoutEffect(() => {
    if (feed.intentId === lastIntentId.current) return;
    lastIntentId.current = feed.intentId;
    const el = listRef.current;
    if (!el) return;
    const { intent } = feed;
    if (intent.kind === "edge") {
      el.scrollTop = intent.edge === "top" ? 0 : el.scrollHeight;
    } else if (intent.kind === "center") {
      const target = el.querySelector<HTMLElement>(`[data-seq="${intent.seq}"]`);
      target?.scrollIntoView({ block: "center" });
    } else if (intent.kind === "anchor") {
      const target = el.querySelector<HTMLElement>(`[data-seq="${intent.seq}"]`);
      if (target) {
        const diff = target.getBoundingClientRect().top - el.getBoundingClientRect().top - intent.offset;
        el.scrollTop += diff;
      }
    }
  }, [feed]);

  useEffect(() => {
    const el = listRef.current;
    if (!el) return;
    let raf = 0;
    const onScroll = () => {
      if (raf) return;
      raf = requestAnimationFrame(() => {
        raf = 0;
        const rows = el.querySelectorAll<HTMLElement>("[data-seq]");
        const bottom = el.getBoundingClientRect().bottom;
        let lastSeq: number | null = null;
        for (const r of rows) {
          if (r.getBoundingClientRect().top < bottom - 12) {
            const seq = Number(r.dataset.seq);
            if (Number.isFinite(seq)) lastSeq = seq;
          }
        }
        if (lastSeq !== null) onVisibleSeq(lastSeq);
      });
    };
    el.addEventListener("scroll", onScroll, { passive: true });
    return () => {
      cancelAnimationFrame(raf);
      el.removeEventListener("scroll", onScroll);
    };
  }, [onVisibleSeq]);

  return (
    <div className="feed-wrap">
      <div className="feed-scroll" ref={listRef}>
        {feed.hasMoreBefore && (
          <div className="feed-pager">
            <button type="button" className="btn" disabled={feed.loading} onClick={() => onLoadOlder(captureAnchor())}>
              {t("feed.loadOlder")}
            </button>
          </div>
        )}

        {!feed.loading && feed.messages.length === 0 && <div className="feed-empty">{t("feed.empty")}</div>}

        {feed.messages.map((m, idx) => {
          const prev = idx > 0 ? feed.messages[idx - 1] : undefined;
          const showDate = !prev || prev.date_key !== m.date_key;
          const isSelf = selfParticipantId !== null && m.sender_id === selfParticipantId;
          return (
            <div key={m.id}>
              {showDate && (
                <div className="date-divider">
                  <span>{formatDateKey(m.date_key, locale)}</span>
                </div>
              )}
              <MessageBubble
                msg={m}
                isSelf={isSelf}
                highlighted={highlightSeq === m.seq_id}
                onToggleStar={onToggleStar}
                onOpenLightbox={onOpenLightbox}
              />
            </div>
          );
        })}

        {feed.hasMoreAfter && (
          <div className="feed-pager">
            <button type="button" className="btn" disabled={feed.loading} onClick={() => onLoadNewer(captureAnchor())}>
              {t("feed.loadNewer")}
            </button>
          </div>
        )}
      </div>

      <div className="feed-fab-group">
        <button
          type="button"
          className="icon-btn fab glass"
          title={t("feed.jumpTop")}
          aria-label={t("feed.jumpTop")}
          onClick={() => onJumpEdge("top")}
        >
          <ArrowUp size={17} />
        </button>
        <button
          type="button"
          className="icon-btn fab glass"
          title={t("feed.jumpBottom")}
          aria-label={t("feed.jumpBottom")}
          onClick={() => onJumpEdge("bottom")}
        >
          <ArrowDown size={17} />
        </button>
      </div>
    </div>
  );
}
