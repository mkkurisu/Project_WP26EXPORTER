import type {
  ChatRecord,
  DateCount,
  GalleryPage,
  ImportProgress,
  ImportSummary,
  MediaType,
  MessageRecord,
  PageQuery,
  PageResult,
  Participant,
  PlatformInfo,
  SearchResult,
} from "./types";

/** Typed mirror of the Wails-bound Go `App` methods (window.go.main.App). */
export interface DesktopApi {
  GetPlatformInfo(): Promise<PlatformInfo>;
  PickZipFile(): Promise<string>;
  PickFolder(): Promise<string>;
  ImportZip(path: string): Promise<ImportSummary>;
  ImportFolder(path: string, copyMedia: boolean): Promise<ImportSummary>;
  ListChats(): Promise<ChatRecord[] | null>;
  DeleteChat(chatId: string): Promise<void>;
  ListParticipants(chatId: string): Promise<Participant[] | null>;
  SetSelfParticipant(chatId: string, participantId: number): Promise<void>;
  SetLastReadSeq(chatId: string, seqId: number): Promise<void>;
  GetMessagesPage(chatId: string, query: PageQuery): Promise<PageResult>;
  SearchMessages(chatId: string, query: string, limit: number, offset: number): Promise<SearchResult>;
  ListAvailableDates(chatId: string): Promise<DateCount[] | null>;
  GetFirstSeqForDate(chatId: string, dateKey: string): Promise<number | null>;
  ToggleStar(chatId: string, messageId: number): Promise<boolean>;
  ListStarredMessages(chatId: string): Promise<MessageRecord[] | null>;
  ListMediaGallery(chatId: string, category: MediaType, limit: number, offset: number): Promise<GalleryPage>;
  ExitApp(): Promise<void>;
}

interface WailsRuntime {
  EventsOnMultiple(name: string, cb: (...data: unknown[]) => void, max: number): () => void;
}

declare global {
  interface Window {
    go?: { main?: { App?: DesktopApi } };
    runtime?: WailsRuntime;
  }
}

function bound(): DesktopApi {
  const app = window.go?.main?.App;
  if (!app) throw new Error("Wails bindings unavailable");
  return app;
}

/** Lazily resolves each call so the module can load before Wails injects bindings. */
export const api: DesktopApi = new Proxy({} as DesktopApi, {
  get(_target, prop: string) {
    return (...args: unknown[]) => {
      const fn = (bound() as unknown as Record<string, (...a: unknown[]) => Promise<unknown>>)[prop];
      if (!fn) return Promise.reject(new Error(`Missing binding: ${prop}`));
      return fn(...args);
    };
  },
});

export const IMPORT_PROGRESS_EVENT = "import-progress";

export function onImportProgress(cb: (p: ImportProgress) => void): () => void {
  const rt = window.runtime;
  if (!rt) return () => undefined;
  return rt.EventsOnMultiple(IMPORT_PROGRESS_EVENT, (data) => cb(data as ImportProgress), -1);
}

export function buildMediaUrl(chatId: string, filename: string, mediaOrigin: string): string {
  return `${mediaOrigin}/${encodeURIComponent(chatId)}/${encodeURIComponent(filename)}`;
}

export function errorText(err: unknown): string {
  if (err instanceof Error) return err.message;
  return typeof err === "string" ? err : JSON.stringify(err);
}
