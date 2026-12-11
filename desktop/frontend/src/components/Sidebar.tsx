import { useState } from "react";
import { FileArchive, FolderOpen, MessageSquare, Power, Settings, Trash2 } from "lucide-react";
import type { ChatRecord } from "../api/types";
import { useI18n } from "../i18n";
import type { ImportKind } from "../hooks/useChats";
import { ConfirmDialog } from "./ConfirmDialog";
import { api } from "../api/desktopClient";

interface Props {
  chats: ChatRecord[];
  activeId: string | null;
  importing: boolean;
  onSelect: (id: string) => void;
  onDelete: (id: string) => void;
  onImport: (kind: ImportKind) => void;
  onSettings: () => void;
}

export function Sidebar({ chats, activeId, importing, onSelect, onDelete, onImport, onSettings }: Props) {
  const { t, locale } = useI18n();
  const [pendingDelete, setPendingDelete] = useState<ChatRecord | null>(null);
  const nf = new Intl.NumberFormat(locale);

  return (
    <aside className="sidebar glass">
      <div className="sidebar-head">
        <span className="sidebar-title">{t("appName")}</span>
      </div>
      <div className="sidebar-actions">
        <button type="button" className="btn btn-primary" disabled={importing} onClick={() => onImport("zip")}>
          <FileArchive size={16} />
          <span>{t("sidebar.importZip")}</span>
        </button>
        <button type="button" className="btn" disabled={importing} onClick={() => onImport("folder")}>
          <FolderOpen size={16} />
          <span>{t("sidebar.importFolder")}</span>
        </button>
      </div>
      <div className="sidebar-section">{t("sidebar.chats")}</div>
      <ul className="chat-list">
        {chats.length === 0 && <li className="chat-list-empty">{t("sidebar.noChats")}</li>}
        {chats.map((c) => (
          <li key={c.id}>
            <div
              role="button"
              tabIndex={0}
              className={`chat-item ${c.id === activeId ? "active" : ""}`}
              onClick={() => onSelect(c.id)}
              onKeyDown={(e) => e.key === "Enter" && onSelect(c.id)}
            >
              <MessageSquare size={16} className="chat-item-icon" />
              <div className="chat-item-text">
                <span className="chat-item-title">{c.title}</span>
                <span className="chat-item-sub">{t("sidebar.messageCount", { count: nf.format(c.message_count) })}</span>
              </div>
              <button
                type="button"
                className="icon-btn chat-item-delete"
                title={t("sidebar.deleteChat")}
                aria-label={t("sidebar.deleteChat")}
                onClick={(e) => {
                  e.stopPropagation();
                  setPendingDelete(c);
                }}
              >
                <Trash2 size={15} />
              </button>
            </div>
          </li>
        ))}
      </ul>
      <div className="sidebar-foot">
        <button type="button" className="btn btn-ghost" onClick={onSettings}>
          <Settings size={16} />
          <span>{t("sidebar.settings")}</span>
        </button>
        <button
          type="button"
          className="icon-btn"
          title={t("sidebar.exit")}
          aria-label={t("sidebar.exit")}
          onClick={() => void api.ExitApp()}
        >
          <Power size={16} />
        </button>
      </div>
      {pendingDelete && (
        <ConfirmDialog
          title={t("confirm.deleteTitle")}
          body={t("confirm.deleteBody", { title: pendingDelete.title })}
          confirmLabel={t("common.delete")}
          onCancel={() => setPendingDelete(null)}
          onConfirm={() => {
            onDelete(pendingDelete.id);
            setPendingDelete(null);
          }}
        />
      )}
    </aside>
  );
}
