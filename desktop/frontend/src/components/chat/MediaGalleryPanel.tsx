import { useCallback, useEffect, useState } from "react";
import { FileText, Film, Music } from "lucide-react";
import { api, errorText } from "../../api/desktopClient";
import type { MediaType, MessageRecord } from "../../api/types";
import { useI18n, type MessageKey } from "../../i18n";
import { useMediaUrl } from "../../platform";
import { formatDateKey } from "./format";

const TABS: readonly MediaType[] = ["image", "gif", "video", "audio", "sticker", "document"];
const PAGE = 48;

interface Props {
  chatId: string;
  onOpenLightbox: (msg: MessageRecord, list: MessageRecord[]) => void;
  onJump: (seqId: number) => void;
  onError: (msg: string) => void;
}

export function MediaGalleryPanel({ chatId, onOpenLightbox, onJump, onError }: Props) {
  const { t, locale } = useI18n();
  const mediaUrl = useMediaUrl();
  const [tab, setTab] = useState<MediaType>("image");
  const [items, setItems] = useState<MessageRecord[]>([]);
  const [total, setTotal] = useState(0);
  const [hasMore, setHasMore] = useState(false);
  const [loading, setLoading] = useState(false);

  const load = useCallback(
    async (cat: MediaType, offset: number, append: boolean) => {
      setLoading(true);
      try {
        const res = await api.ListMediaGallery(chatId, cat, PAGE, offset);
        const list = res.items ?? [];
        setItems((prev) => (append ? [...prev, ...list] : list));
        setTotal(res.total);
        setHasMore(res.has_more);
      } catch (err) {
        onError(errorText(err));
      } finally {
        setLoading(false);
      }
    },
    [chatId, onError],
  );

  useEffect(() => {
    setItems([]);
    void load(tab, 0, false);
  }, [tab, load]);

  const nf = new Intl.NumberFormat(locale);
  const isGrid = tab === "image" || tab === "gif" || tab === "sticker" || tab === "video";

  return (
    <div className="panel">
      <div className="gallery-tabs" role="tablist">
        {TABS.map((cat) => (
          <button
            key={cat}
            type="button"
            role="tab"
            aria-selected={tab === cat}
            className={`tab-btn ${tab === cat ? "active" : ""}`}
            onClick={() => setTab(cat)}
          >
            {t(`gallery.tab.${cat}` as MessageKey)}
          </button>
        ))}
      </div>

      <div className="panel-meta">{t("gallery.count", { count: nf.format(total) })}</div>

      {!loading && items.length === 0 && <div className="panel-empty">{t("gallery.empty")}</div>}

      <div className={isGrid ? "gallery-grid" : "gallery-list"}>
        {items.map((m) => {
          const fname = m.media_filename ?? "";
          const src = mediaUrl(m.chat_id, fname);
          if (tab === "image" || tab === "gif" || tab === "sticker") {
            return (
              <button
                key={m.id}
                type="button"
                className="gallery-thumb"
                title={fname}
                onClick={() => onOpenLightbox(m, items)}
              >
                <img src={src} alt={fname} loading="lazy" decoding="async" />
              </button>
            );
          }
          if (tab === "video") {
            // Lightweight video card only; <video> mounts exclusively inside Lightbox.
            return (
              <button
                key={m.id}
                type="button"
                className="gallery-video-card"
                title={fname}
                onClick={() => onOpenLightbox(m, items)}
              >
                <Film size={22} />
                <span className="gallery-card-name">{fname}</span>
                <span className="gallery-card-date">{formatDateKey(m.date_key, locale)}</span>
              </button>
            );
          }
          return (
            <button key={m.id} type="button" className="hit-item gallery-row" onClick={() => onJump(m.seq_id)}>
              {tab === "audio" ? <Music size={16} /> : <FileText size={16} />}
              <div className="gallery-row-text">
                <span className="gallery-card-name">{fname}</span>
                <span className="hit-date">{formatDateKey(m.date_key, locale)}</span>
              </div>
            </button>
          );
        })}
      </div>

      {hasMore && (
        <button type="button" className="btn panel-more" disabled={loading} onClick={() => void load(tab, items.length, true)}>
          {t("common.loadMore")}
        </button>
      )}
    </div>
  );
}
