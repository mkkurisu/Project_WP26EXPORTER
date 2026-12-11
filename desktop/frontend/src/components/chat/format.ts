import type { MediaType } from "../../api/types";

const ATTACH_MARKERS = "dosya ekli|dosya eklendi|file attached|datei angehängt";
const FILE_ATTACHED_RE = new RegExp(`(^|\\n)[^\\n]*?\\.[\\p{L}\\p{N}]{1,6}\\s*\\((?:${ATTACH_MARKERS})\\)[ \\t]*`, "giu");
const ANGLE_ATTACHED_RE = /<(?:attached|angehängt):[^>]*>/giu;
const INVISIBLE_RE = /[\u200e\u200f\ufeff]/g;

/** Defensively strips leftover "<filename> (file attached)" lines, keeping only the caption. */
export function cleanCaption(body: string, filename: string | null): string {
  let text = body.replace(INVISIBLE_RE, "");
  text = text.replace(FILE_ATTACHED_RE, "$1").replace(ANGLE_ATTACHED_RE, "");
  if (filename && text.trim() === filename) text = "";
  return text.trim();
}

export function isVisualMedia(t: MediaType | null): boolean {
  return t === "image" || t === "gif" || t === "sticker" || t === "video";
}

const timeFmtCache = new Map<string, Intl.DateTimeFormat>();
const dateFmtCache = new Map<string, Intl.DateTimeFormat>();

// Core stores export wall-clock times as UTC epochs, so format in UTC to preserve them.
export function formatTime(ms: number, locale: string): string {
  let f = timeFmtCache.get(locale);
  if (!f) {
    f = new Intl.DateTimeFormat(locale, { hour: "2-digit", minute: "2-digit", timeZone: "UTC" });
    timeFmtCache.set(locale, f);
  }
  return f.format(ms);
}

export function formatDateKey(dateKey: string, locale: string): string {
  let f = dateFmtCache.get(locale);
  if (!f) {
    f = new Intl.DateTimeFormat(locale, { day: "numeric", month: "long", year: "numeric", timeZone: "UTC" });
    dateFmtCache.set(locale, f);
  }
  const ms = Date.parse(`${dateKey}T00:00:00Z`);
  return Number.isNaN(ms) ? dateKey : f.format(ms);
}

export function formatDuration(sec: number): string {
  if (!Number.isFinite(sec) || sec < 0) return "0:00";
  const s = Math.floor(sec % 60);
  const m = Math.floor(sec / 60);
  return `${m}:${s.toString().padStart(2, "0")}`;
}

/** Splits an FTS snippet with [match] markers into plain/highlighted segments. */
export function snippetParts(snippet: string): { text: string; hit: boolean }[] {
  const parts: { text: string; hit: boolean }[] = [];
  const re = /\[([^\]]*)\]/g;
  let last = 0;
  for (let m = re.exec(snippet); m; m = re.exec(snippet)) {
    if (m.index > last) parts.push({ text: snippet.slice(last, m.index), hit: false });
    parts.push({ text: m[1] ?? "", hit: true });
    last = m.index + m[0].length;
  }
  if (last < snippet.length) parts.push({ text: snippet.slice(last), hit: false });
  return parts;
}
