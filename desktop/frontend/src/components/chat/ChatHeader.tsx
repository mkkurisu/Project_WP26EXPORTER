import { Calendar, Image as ImageIcon, Search, Star, User } from "lucide-react";
import type { ChatRecord, Participant } from "../../api/types";
import { useI18n } from "../../i18n";

export type DrawerTab = "search" | "date" | "starred" | "gallery";

interface Props {
  chat: ChatRecord;
  participants: Participant[];
  activeTab: DrawerTab | null;
  onSetSelf: (participantId: number) => void;
  onToggleTab: (tab: DrawerTab) => void;
}

export function ChatHeader({ chat, participants, activeTab, onSetSelf, onToggleTab }: Props) {
  const { t, locale } = useI18n();
  const nf = new Intl.NumberFormat(locale);

  return (
    <header className="chat-header glass">
      <div className="chat-header-info">
        <h1 className="chat-header-title">{chat.title}</h1>
        <span className="chat-header-sub">{t("sidebar.messageCount", { count: nf.format(chat.message_count) })}</span>
      </div>

      <div className="chat-header-controls">
        <label className="whoami-wrap" title={t("header.whoAmI")}>
          <User size={15} />
          <select
            className="input whoami-select"
            aria-label={t("header.whoAmI")}
            value={chat.self_participant_id ?? 0}
            onChange={(e) => onSetSelf(Number(e.target.value))}
          >
            <option value={0}>{t("header.whoAmI")}: {t("header.notSet")}</option>
            {participants.map((p) => (
              <option key={p.id} value={p.id}>
                {p.name} ({nf.format(p.message_count)})
              </option>
            ))}
          </select>
        </label>

        <button
          type="button"
          className={`icon-btn ${activeTab === "search" ? "active" : ""}`}
          title={t("header.search")}
          aria-label={t("header.search")}
          onClick={() => onToggleTab("search")}
        >
          <Search size={17} />
        </button>
        <button
          type="button"
          className={`icon-btn ${activeTab === "date" ? "active" : ""}`}
          title={t("header.dateJump")}
          aria-label={t("header.dateJump")}
          onClick={() => onToggleTab("date")}
        >
          <Calendar size={17} />
        </button>
        <button
          type="button"
          className={`icon-btn ${activeTab === "starred" ? "active" : ""}`}
          title={t("header.starred")}
          aria-label={t("header.starred")}
          onClick={() => onToggleTab("starred")}
        >
          <Star size={17} />
        </button>
        <button
          type="button"
          className={`icon-btn ${activeTab === "gallery" ? "active" : ""}`}
          title={t("header.gallery")}
          aria-label={t("header.gallery")}
          onClick={() => onToggleTab("gallery")}
        >
          <ImageIcon size={17} />
        </button>
      </div>
    </header>
  );
}
