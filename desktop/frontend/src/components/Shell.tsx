import { useCallback, useEffect, useState } from "react";
import { PanelLeft } from "lucide-react";
import { api, errorText } from "../api/desktopClient";
import type { ChatRecord, ImportSummary } from "../api/types";
import { useI18n } from "../i18n";
import { PlatformProvider } from "../platform";
import { useChats, useImport } from "../hooks/useChats";
import { useLastActiveChat } from "../hooks/useLastRead";
import { Sidebar } from "./Sidebar";
import { EmptyState } from "./EmptyState";
import { BootScreen } from "./BootScreen";
import { ImportProgressBanner } from "./ImportProgressBanner";
import { Toast } from "./Toast";
import { SettingsModal } from "./settings/SettingsModal";
import { ChatView } from "./chat/ChatView";

export function Shell() {
  const { t } = useI18n();
  const [booted, setBooted] = useState(false);
  const [platform, setPlatform] = useState({ os: "", mediaOrigin: "" });
  const [sidebarOpen, setSidebarOpen] = useState(true);
  const [settingsOpen, setSettingsOpen] = useState(false);
  const [toast, setToast] = useState<string | null>(null);
  const [activeId, setActiveId] = useLastActiveChat();

  const showError = useCallback((msg: string) => setToast(t("common.error", { error: msg })), [t]);
  const { chats, setChats, refresh, remove } = useChats(showError);

  const onImported = useCallback(
    (summary: ImportSummary) => {
      setToast(t("import.success", { title: summary.chat.title }));
      void refresh().then(() => setActiveId(summary.chat.id));
    },
    [refresh, setActiveId, t],
  );
  const onImportError = useCallback((msg: string) => setToast(t("import.failed", { error: msg })), [t]);
  const { importState, runImport } = useImport(onImported, onImportError);

  useEffect(() => {
    let alive = true;
    Promise.all([api.GetPlatformInfo(), refresh()])
      .then(([info]) => alive && setPlatform(info))
      .catch((err: unknown) => alive && showError(errorText(err)))
      .finally(() => alive && setBooted(true));
    return () => {
      alive = false;
    };
  }, []);

  const activeChat = chats.find((c) => c.id === activeId) ?? null;

  const patchChat = useCallback(
    (id: string, patch: Partial<ChatRecord>) =>
      setChats((list) => list.map((c) => (c.id === id ? { ...c, ...patch } : c))),
    [setChats],
  );

  const onDelete = useCallback(
    async (id: string) => {
      if (id === activeId) setActiveId(null);
      await remove(id);
    },
    [activeId, remove, setActiveId],
  );

  if (!booted) return <BootScreen />;

  return (
    <PlatformProvider value={platform}>
      <div className={`shell ${sidebarOpen ? "" : "sidebar-collapsed"}`}>
        <button
          type="button"
          className="icon-btn sidebar-toggle"
          title={t("sidebar.toggle")}
          aria-label={t("sidebar.toggle")}
          onClick={() => setSidebarOpen((v) => !v)}
        >
          <PanelLeft size={18} />
        </button>
        {sidebarOpen && (
          <Sidebar
            chats={chats}
            activeId={activeId}
            importing={importState.active}
            onSelect={setActiveId}
            onDelete={onDelete}
            onImport={runImport}
            onSettings={() => setSettingsOpen(true)}
          />
        )}
        <main className="main-area">
          {activeChat ? (
            <ChatView chat={activeChat} onPatchChat={patchChat} onError={showError} />
          ) : (
            <EmptyState importing={importState.active} onImport={runImport} />
          )}
        </main>
      </div>
      {importState.active && <ImportProgressBanner progress={importState.progress} />}
      {settingsOpen && <SettingsModal onClose={() => setSettingsOpen(false)} />}
      {toast && <Toast message={toast} onDismiss={() => setToast(null)} />}
    </PlatformProvider>
  );
}
