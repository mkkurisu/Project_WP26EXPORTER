import { useCallback, useEffect, useRef, useState } from "react";
import { api, errorText, onImportProgress } from "../api/desktopClient";
import type { ChatRecord, ImportProgress, ImportSummary } from "../api/types";

export type ImportKind = "zip" | "folder";

export interface ImportState {
  active: boolean;
  progress: ImportProgress | null;
}

export function useChats(onError: (msg: string) => void) {
  const [chats, setChats] = useState<ChatRecord[]>([]);
  const onErrorRef = useRef(onError);
  onErrorRef.current = onError;

  const refresh = useCallback(async () => {
    try {
      setChats((await api.ListChats()) ?? []);
    } catch (err) {
      onErrorRef.current(errorText(err));
    }
  }, []);

  const remove = useCallback(
    async (chatId: string) => {
      try {
        await api.DeleteChat(chatId);
      } catch (err) {
        onErrorRef.current(errorText(err));
      }
      await refresh();
    },
    [refresh],
  );

  return { chats, setChats, refresh, remove };
}

export function useImport(onDone: (summary: ImportSummary) => void, onError: (msg: string) => void) {
  const [state, setState] = useState<ImportState>({ active: false, progress: null });
  const unsubRef = useRef<(() => void) | null>(null);

  useEffect(() => () => unsubRef.current?.(), []);

  const run = useCallback(
    async (kind: ImportKind) => {
      let path = "";
      try {
        path = kind === "zip" ? await api.PickZipFile() : await api.PickFolder();
      } catch (err) {
        onError(errorText(err));
        return;
      }
      if (!path) return;
      setState({ active: true, progress: null });
      unsubRef.current = onImportProgress((p) => setState({ active: true, progress: p }));
      try {
        // Desktop default: zero-copy linking of the export folder (copyMedia = false).
        const summary = kind === "zip" ? await api.ImportZip(path) : await api.ImportFolder(path, false);
        onDone(summary);
      } catch (err) {
        onError(errorText(err));
      } finally {
        unsubRef.current?.();
        unsubRef.current = null;
        setState({ active: false, progress: null });
      }
    },
    [onDone, onError],
  );

  return { importState: state, runImport: run };
}
