import { useCallback, useEffect, useRef, useState } from "react";
import { api, errorText } from "../../api/desktopClient";
import type { ChatRecord, MessageRecord, Participant } from "../../api/types";
import { useI18n } from "../../i18n";
import { useSettings } from "../../settings/SettingsContext";
import { useLastRead } from "../../hooks/useLastRead";
import { useMessageFeed } from "../../hooks/useMessageFeed";
import { ChatHeader, type DrawerTab } from "./ChatHeader";
import { MessageFeed } from "./MessageFeed";
import { Drawer } from "./Drawer";
import { SearchPanel } from "./SearchPanel";
import { DateJumpPanel } from "./DateJumpPanel";
import { StarredPanel } from "./StarredPanel";
import { MediaGalleryPanel } from "./MediaGalleryPanel";
import { Lightbox } from "./Lightbox";
import { isVisualMedia } from "./format";

interface Props {
  chat: ChatRecord;
  onPatchChat: (id: string, patch: Partial<ChatRecord>) => void;
  onError: (msg: string) => void;
}

export function ChatView({ chat, onPatchChat, onError }: Props) {
  const { t } = useI18n();
  const { settings } = useSettings();
  const [participants, setParticipants] = useState<Participant[]>([]);
  const [drawerTab, setDrawerTab] = useState<DrawerTab | null>(null);
  const [highlightSeq, setHighlightSeq] = useState<number | null>(null);
  const [lightbox, setLightbox] = useState<{ items: MessageRecord[]; index: number } | null>(null);
  const hlTimer = useRef<number | undefined>(undefined);

  const { feed, openEdge, jumpTo, loadOlder, loadNewer, patchMessage } = useMessageFeed(chat.id, settings.pageSize);
  const reportLastRead = useLastRead(chat.id, (id, seq) => onPatchChat(id, { last_read_seq_id: seq }));

  useEffect(() => {
    setDrawerTab(null);
    setLightbox(null);
    setHighlightSeq(null);
    let alive = true;
    api
      .ListParticipants(chat.id)
      .then((list) => alive && setParticipants(list ?? []))
      .catch((err: unknown) => alive && onError(errorText(err)));

    if (chat.last_read_seq_id && chat.last_read_seq_id > 0) {
      void jumpTo(chat.last_read_seq_id, false);
    } else {
      void openEdge(settings.defaultOpenOrder === "latest" ? "bottom" : "top");
    }
    return () => {
      alive = false;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [chat.id]);

  useEffect(() => {
    if (feed.error) onError(feed.error);
  }, [feed.error, onError]);

  const jumpAndHighlight = useCallback(
    (seq: number) => {
      setHighlightSeq(seq);
      window.clearTimeout(hlTimer.current);
      hlTimer.current = window.setTimeout(() => setHighlightSeq(null), 1800);
      void jumpTo(seq, true);
    },
    [jumpTo],
  );

  const onSetSelf = useCallback(
    async (pid: number) => {
      try {
        await api.SetSelfParticipant(chat.id, pid);
        onPatchChat(chat.id, { self_participant_id: pid > 0 ? pid : null });
      } catch (err) {
        onError(errorText(err));
      }
    },
    [chat.id, onPatchChat, onError],
  );

  const onToggleStar = useCallback(
    async (msg: MessageRecord) => {
      try {
        const next = await api.ToggleStar(chat.id, msg.id);
        patchMessage(msg.id, { is_starred: next });
      } catch (err) {
        onError(errorText(err));
      }
    },
    [chat.id, patchMessage, onError],
  );

  const openFromFeed = useCallback(
    (msg: MessageRecord) => {
      const visual = feed.messages.filter((m) => m.media_filename && isVisualMedia(m.media_type));
      const idx = visual.findIndex((m) => m.id === msg.id);
      if (idx >= 0) setLightbox({ items: visual, index: idx });
    },
    [feed.messages],
  );

  const openFromGallery = useCallback((msg: MessageRecord, list: MessageRecord[]) => {
    const idx = list.findIndex((m) => m.id === msg.id);
    if (idx >= 0) setLightbox({ items: list, index: idx });
  }, []);

  const drawerTitle =
    drawerTab === "search"
      ? t("search.title")
      : drawerTab === "date"
        ? t("date.title")
        : drawerTab === "starred"
          ? t("starred.title")
          : t("gallery.title");

  return (
    <div className="chat-view">
      <ChatHeader
        chat={chat}
        participants={participants}
        activeTab={drawerTab}
        onSetSelf={(pid) => void onSetSelf(pid)}
        onToggleTab={(tab) => setDrawerTab((cur) => (cur === tab ? null : tab))}
      />
      <div className="chat-workspace">
        <MessageFeed
          feed={feed}
          selfParticipantId={chat.self_participant_id}
          highlightSeq={highlightSeq}
          onLoadOlder={loadOlder}
          onLoadNewer={loadNewer}
          onJumpEdge={(edge) => void openEdge(edge)}
          onVisibleSeq={reportLastRead}
          onToggleStar={(m) => void onToggleStar(m)}
          onOpenLightbox={openFromFeed}
        />
        {drawerTab && (
          <Drawer title={drawerTitle} onClose={() => setDrawerTab(null)}>
            {drawerTab === "search" && <SearchPanel chatId={chat.id} onJump={jumpAndHighlight} onError={onError} />}
            {drawerTab === "date" && <DateJumpPanel chatId={chat.id} onJump={jumpAndHighlight} onError={onError} />}
            {drawerTab === "starred" && <StarredPanel chatId={chat.id} onJump={jumpAndHighlight} onError={onError} />}
            {drawerTab === "gallery" && (
              <MediaGalleryPanel
                chatId={chat.id}
                onOpenLightbox={openFromGallery}
                onJump={jumpAndHighlight}
                onError={onError}
              />
            )}
          </Drawer>
        )}
      </div>
      {lightbox && (
        <Lightbox
          items={lightbox.items}
          index={lightbox.index}
          onIndexChange={(next) => setLightbox((lb) => (lb ? { ...lb, index: next } : null))}
          onClose={() => setLightbox(null)}
        />
      )}
    </div>
  );
}
