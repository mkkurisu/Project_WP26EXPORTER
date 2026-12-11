import { EyeOff, FileText, Film, Star } from "lucide-react";
import type { MessageRecord } from "../../api/types";
import { useI18n } from "../../i18n";
import { useMediaUrl } from "../../platform";
import { AudioPlayer } from "./AudioPlayer";
import { cleanCaption, formatTime, isVisualMedia } from "./format";

interface Props {
  msg: MessageRecord;
  isSelf: boolean;
  highlighted: boolean;
  onToggleStar: (msg: MessageRecord) => void;
  onOpenLightbox: (msg: MessageRecord) => void;
}

export function MessageBubble({ msg, isSelf, highlighted, onToggleStar, onOpenLightbox }: Props) {
  const { t, locale } = useI18n();
  const mediaUrl = useMediaUrl();

  if (msg.is_system) {
    return (
      <div className="msg-row msg-system" data-seq={msg.seq_id}>
        <div className={`system-pill ${highlighted ? "msg-highlight" : ""}`}>{msg.body}</div>
      </div>
    );
  }

  const caption = cleanCaption(msg.body, msg.media_filename);
  const src = msg.media_filename ? mediaUrl(msg.chat_id, msg.media_filename) : null;
  const mt = msg.media_type;

  return (
    <div className={`msg-row ${isSelf ? "self" : "other"}`} data-seq={msg.seq_id}>
      <article className={`bubble ${isSelf ? "bubble-self" : "bubble-other"} ${highlighted ? "msg-highlight" : ""}`}>
        {!isSelf && msg.sender_name && <div className="bubble-sender">{msg.sender_name}</div>}

        {msg.is_empty_placeholder && (
          <div className="badge-viewonce">
            <EyeOff size={14} />
            <span>{t("feed.viewOnce")}</span>
          </div>
        )}

        {src && (mt === "image" || mt === "gif" || mt === "sticker") && (
          <button
            type="button"
            className={`media-btn ${mt === "sticker" ? "media-sticker" : ""}`}
            aria-label={t("feed.openMedia")}
            onClick={() => onOpenLightbox(msg)}
          >
            <img src={src} alt={msg.media_filename ?? ""} loading="lazy" decoding="async" />
          </button>
        )}

        {src && mt === "video" && (
          <button
            type="button"
            className="media-card video-card"
            aria-label={t("feed.openMedia")}
            onClick={() => onOpenLightbox(msg)}
          >
            <Film size={22} />
            <div className="media-card-text">
              <span className="media-card-title">{t("feed.video")}</span>
              <span className="media-card-sub">{msg.media_filename}</span>
            </div>
          </button>
        )}

        {src && mt === "audio" && <AudioPlayer src={src} />}

        {src && mt === "document" && (
          <a className="media-card doc-card" href={src} download={msg.media_filename ?? undefined}>
            <FileText size={20} />
            <div className="media-card-text">
              <span className="media-card-title">{t("feed.document")}</span>
              <span className="media-card-sub">{msg.media_filename}</span>
            </div>
          </a>
        )}

        {msg.is_deleted ? (
          <p className="bubble-deleted">{t("feed.deleted")}</p>
        ) : (
          caption && <p className="bubble-body">{caption}</p>
        )}

        <div className="bubble-meta">
          {msg.is_edited && <span className="meta-edited">{t("feed.edited")}</span>}
          <time className="meta-time">{formatTime(msg.timestamp_ms, locale)}</time>
          <button
            type="button"
            className={`star-btn ${msg.is_starred ? "starred" : ""}`}
            title={msg.is_starred ? t("feed.unstar") : t("feed.star")}
            aria-label={msg.is_starred ? t("feed.unstar") : t("feed.star")}
            onClick={() => onToggleStar(msg)}
          >
            <Star size={13} fill={msg.is_starred ? "currentColor" : "none"} />
          </button>
          {src && isVisualMedia(mt) && <span className="sr-only">{msg.media_filename}</span>}
        </div>
      </article>
    </div>
  );
}
