import { useEffect, useState } from "react";
import { api, errorText } from "../../api/desktopClient";
import type { MessageRecord } from "../../api/types";
import { useI18n } from "../../i18n";
import { cleanCaption, formatDateKey, formatTime } from "./format";

interface Props {
  chatId: string;
  onJump: (seqId: number) => void;
  onError: (msg: string) => void;
}

export function StarredPanel({ chatId, onJump, onError }: Props) {
  const { t, locale } = useI18n();
  const [items, setItems] = useState<MessageRecord[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let alive = true;
    setLoading(true);
    api
      .ListStarredMessages(chatId)
      .then((res) => alive && setItems(res ?? []))
      .catch((err: unknown) => alive && onError(errorText(err)))
      .finally(() => alive && setLoading(false));
    return () => {
      alive = false;
    };
  }, [chatId, onError]);

  if (loading) return <div className="panel-empty">{t("common.loading")}</div>;
  if (items.length === 0) return <div className="panel-empty">{t("starred.empty")}</div>;

  return (
    <div className="panel">
      <ul className="hit-list">
        {items.map((m) => {
          const text = cleanCaption(m.body, m.media_filename) || m.media_filename || "";
          return (
            <li key={m.id}>
              <button type="button" className="hit-item" onClick={() => onJump(m.seq_id)}>
                <div className="hit-head">
                  <span className="hit-sender">{m.sender_name ?? ""}</span>
                  <span className="hit-date">
                    {formatDateKey(m.date_key, locale)} · {formatTime(m.timestamp_ms, locale)}
                  </span>
                </div>
                <p className="hit-snippet">{text}</p>
              </button>
            </li>
          );
        })}
      </ul>
    </div>
  );
}
