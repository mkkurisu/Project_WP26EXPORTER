import { useCallback, useEffect, useRef, useState } from "react";
import { api, errorText } from "../api/desktopClient";

/** Debounces last-read persistence and flushes on chat change, unmount and window unload. */
export function useLastRead(chatId: string, onPersisted: (chatId: string, seq: number) => void) {
  const pending = useRef<number | null>(null);
  const timer = useRef<number | undefined>(undefined);
  const persistedRef = useRef(onPersisted);
  persistedRef.current = onPersisted;

  const flush = useCallback(() => {
    window.clearTimeout(timer.current);
    const seq = pending.current;
    if (seq === null) return;
    pending.current = null;
    api.SetLastReadSeq(chatId, seq).then(
      () => persistedRef.current(chatId, seq),
      (err: unknown) => console.warn(errorText(err)),
    );
  }, [chatId]);

  const report = useCallback(
    (seq: number) => {
      pending.current = seq;
      window.clearTimeout(timer.current);
      timer.current = window.setTimeout(flush, 800);
    },
    [flush],
  );

  useEffect(() => {
    window.addEventListener("beforeunload", flush);
    return () => {
      window.removeEventListener("beforeunload", flush);
      flush();
    };
  }, [flush]);

  return report;
}

/** Persists the last active chat ID across launches. */
const LAST_CHAT_KEY = "nekoparse.lastActiveChatId";

export function useLastActiveChat(): [string | null, (id: string | null) => void] {
  const [id, setId] = useState<string | null>(() => localStorage.getItem(LAST_CHAT_KEY));
  const set = useCallback((next: string | null) => {
    if (next) localStorage.setItem(LAST_CHAT_KEY, next);
    else localStorage.removeItem(LAST_CHAT_KEY);
    setId(next);
  }, []);
  return [id, set];
}
