import { useCallback, useEffect, useRef, useState } from "react";
import { ChevronLeft, ChevronRight, X } from "lucide-react";
import type { MessageRecord } from "../../api/types";
import { useI18n } from "../../i18n";
import { useMediaUrl } from "../../platform";

interface Props {
  items: MessageRecord[];
  index: number;
  onIndexChange: (next: number) => void;
  onClose: () => void;
}

export function Lightbox({ items, index, onIndexChange, onClose }: Props) {
  const { t } = useI18n();
  const mediaUrl = useMediaUrl();
  const videoRef = useRef<HTMLVideoElement | null>(null);
  const [zoom, setZoom] = useState(1);
  const [pan, setPan] = useState({ x: 0, y: 0 });
  const dragRef = useRef<{ x: number; y: number; px: number; py: number } | null>(null);

  const item = items[index];
  const canPrev = index > 0;
  const canNext = index < items.length - 1;

  const releaseVideo = useCallback(() => {
    const v = videoRef.current;
    if (!v) return;
    v.pause();
    v.removeAttribute("src");
    v.load();
  }, []);

  const close = useCallback(() => {
    releaseVideo();
    onClose();
  }, [releaseVideo, onClose]);

  const go = useCallback(
    (delta: number) => {
      const next = index + delta;
      if (next < 0 || next >= items.length) return;
      releaseVideo();
      setZoom(1);
      setPan({ x: 0, y: 0 });
      onIndexChange(next);
    },
    [index, items.length, releaseVideo, onIndexChange],
  );

  useEffect(() => () => releaseVideo(), [releaseVideo]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") close();
      else if (e.key === "ArrowLeft") go(-1);
      else if (e.key === "ArrowRight") go(1);
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [close, go]);

  if (!item || !item.media_filename) return null;
  const src = mediaUrl(item.chat_id, item.media_filename);
  const isVideo = item.media_type === "video";

  const onWheel = (e: React.WheelEvent) => {
    if (isVideo) return;
    e.preventDefault();
    const factor = e.deltaY < 0 ? 1.2 : 1 / 1.2;
    setZoom((z) => {
      const next = Math.min(5, Math.max(1, Number((z * factor).toFixed(2))));
      if (next === 1) setPan({ x: 0, y: 0 });
      return next;
    });
  };

  return (
    <div className="lightbox" role="dialog" aria-modal="true" onClick={close}>
      <div className="lightbox-bar" onClick={(e) => e.stopPropagation()}>
        <span className="lightbox-name">{item.media_filename}</span>
        {!isVideo && zoom > 1 && <span className="lightbox-zoom">{t("lightbox.zoom", { level: zoom })}</span>}
        <button type="button" className="icon-btn" aria-label={t("common.close")} onClick={close}>
          <X size={20} />
        </button>
      </div>

      {canPrev && (
        <button
          type="button"
          className="icon-btn lightbox-nav prev"
          aria-label={t("lightbox.prev")}
          onClick={(e) => {
            e.stopPropagation();
            go(-1);
          }}
        >
          <ChevronLeft size={26} />
        </button>
      )}

      <div
        className="lightbox-stage"
        onClick={(e) => e.stopPropagation()}
        onWheel={onWheel}
        onDoubleClick={() => {
          if (isVideo) return;
          if (zoom > 1) {
            setZoom(1);
            setPan({ x: 0, y: 0 });
          } else {
            setZoom(2.5);
          }
        }}
        onPointerDown={(e) => {
          if (isVideo || zoom <= 1) return;
          (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
          dragRef.current = { x: e.clientX, y: e.clientY, px: pan.x, py: pan.y };
        }}
        onPointerMove={(e) => {
          const d = dragRef.current;
          if (!d) return;
          setPan({ x: d.px + (e.clientX - d.x), y: d.py + (e.clientY - d.y) });
        }}
        onPointerUp={() => {
          dragRef.current = null;
        }}
        onPointerCancel={() => {
          dragRef.current = null;
        }}
      >
        {isVideo ? (
          <video ref={videoRef} key={src} className="lightbox-video" src={src} controls autoPlay playsInline />
        ) : (
          <img
            className="lightbox-img"
            src={src}
            alt={item.media_filename}
            draggable={false}
            style={{
              transform: `translate(${pan.x}px, ${pan.y}px) scale(${zoom})`,
              cursor: zoom > 1 ? "grab" : "zoom-in",
            }}
          />
        )}
      </div>

      {canNext && (
        <button
          type="button"
          className="icon-btn lightbox-nav next"
          aria-label={t("lightbox.next")}
          onClick={(e) => {
            e.stopPropagation();
            go(1);
          }}
        >
          <ChevronRight size={26} />
        </button>
      )}
    </div>
  );
}
