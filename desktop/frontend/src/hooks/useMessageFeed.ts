import { useCallback, useRef, useState } from "react";
import { api, errorText } from "../api/desktopClient";
import type { MessageRecord, PageQuery, PageResult } from "../api/types";

export type ScrollIntent =
  | { kind: "none" }
  | { kind: "edge"; edge: "top" | "bottom" }
  | { kind: "center"; seq: number; highlight: boolean }
  | { kind: "anchor"; seq: number; offset: number };

export interface FeedState {
  chatId: string;
  messages: MessageRecord[];
  hasMoreBefore: boolean;
  hasMoreAfter: boolean;
  total: number;
  loading: boolean;
  error: string | null;
  intent: ScrollIntent;
  intentId: number;
}

export type Anchor = { seq: number; offset: number } | null;

const MAX_WINDOW_PAGES = 4;

function emptyFeed(chatId: string): FeedState {
  return {
    chatId,
    messages: [],
    hasMoreBefore: false,
    hasMoreAfter: false,
    total: 0,
    loading: true,
    error: null,
    intent: { kind: "none" },
    intentId: 0,
  };
}

function anchorIntent(anchor: Anchor): ScrollIntent {
  return anchor ? { kind: "anchor", ...anchor } : { kind: "none" };
}

export function useMessageFeed(chatId: string, pageSize: number) {
  const [state, setState] = useState<FeedState>(() => emptyFeed(chatId));
  const genRef = useRef(0);

  // Synchronous reset on chat switch: stale messages of a previous chat are never rendered.
  let view = state;
  if (state.chatId !== chatId) {
    view = emptyFeed(chatId);
    setState(view);
  }

  const request = useCallback(
    async (q: PageQuery, apply: (s: FeedState, res: PageResult) => FeedState) => {
      const gen = ++genRef.current;
      setState((s) => (s.chatId === chatId ? { ...s, loading: true } : s));
      try {
        const res = await api.GetMessagesPage(chatId, q);
        if (gen !== genRef.current) return;
        setState((s) => (s.chatId === chatId ? apply({ ...s, loading: false, error: null }, res) : s));
      } catch (err) {
        if (gen !== genRef.current) return;
        setState((s) => (s.chatId === chatId ? { ...s, loading: false, error: errorText(err) } : s));
      }
    },
    [chatId],
  );

  const replaceWith = useCallback(
    (q: PageQuery, intent: ScrollIntent) =>
      request(q, (s, res) => ({
        ...s,
        messages: res.messages ?? [],
        hasMoreBefore: res.has_more_before,
        hasMoreAfter: res.has_more_after,
        total: res.total_count,
        intent,
        intentId: s.intentId + 1,
      })),
    [request],
  );

  const openEdge = useCallback(
    (edge: "top" | "bottom") =>
      replaceWith({ mode: edge === "top" ? "oldest" : "latest", anchor_seq: 0, page_size: pageSize }, { kind: "edge", edge }),
    [replaceWith, pageSize],
  );

  const jumpTo = useCallback(
    (seq: number, highlight = true) =>
      replaceWith({ mode: "around", anchor_seq: seq, page_size: pageSize }, { kind: "center", seq, highlight }),
    [replaceWith, pageSize],
  );

  const loadOlder = useCallback(
    (anchor: Anchor) => {
      const first = state.messages[0];
      if (!first || state.loading || !state.hasMoreBefore) return;
      void request({ mode: "before", anchor_seq: first.seq_id, page_size: pageSize }, (s, res) => {
        let msgs = [...(res.messages ?? []), ...s.messages];
        let hasAfter = s.hasMoreAfter;
        const cap = pageSize * MAX_WINDOW_PAGES;
        if (msgs.length > cap) {
          msgs = msgs.slice(0, cap);
          hasAfter = true;
        }
        return {
          ...s,
          messages: msgs,
          hasMoreBefore: res.has_more_before,
          hasMoreAfter: hasAfter,
          total: res.total_count,
          intent: anchorIntent(anchor),
          intentId: s.intentId + 1,
        };
      });
    },
    [state.messages, state.loading, state.hasMoreBefore, request, pageSize],
  );

  const loadNewer = useCallback(
    (anchor: Anchor) => {
      const last = state.messages[state.messages.length - 1];
      if (!last || state.loading || !state.hasMoreAfter) return;
      void request({ mode: "after", anchor_seq: last.seq_id, page_size: pageSize }, (s, res) => {
        let msgs = [...s.messages, ...(res.messages ?? [])];
        let hasBefore = s.hasMoreBefore;
        const cap = pageSize * MAX_WINDOW_PAGES;
        if (msgs.length > cap) {
          msgs = msgs.slice(msgs.length - cap);
          hasBefore = true;
        }
        return {
          ...s,
          messages: msgs,
          hasMoreBefore: hasBefore,
          hasMoreAfter: res.has_more_after,
          total: res.total_count,
          intent: anchorIntent(anchor),
          intentId: s.intentId + 1,
        };
      });
    },
    [state.messages, state.loading, state.hasMoreAfter, request, pageSize],
  );

  const patchMessage = useCallback((id: number, patch: Partial<MessageRecord>) => {
    setState((s) => ({ ...s, messages: s.messages.map((m) => (m.id === id ? { ...m, ...patch } : m)) }));
  }, []);

  return { feed: view, openEdge, jumpTo, loadOlder, loadNewer, patchMessage };
}
