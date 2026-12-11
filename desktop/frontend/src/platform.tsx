import { createContext, useContext, type ReactNode } from "react";
import { buildMediaUrl } from "./api/desktopClient";

interface PlatformValue {
  os: string;
  mediaOrigin: string;
}

const PlatformContext = createContext<PlatformValue>({ os: "", mediaOrigin: "" });

export function PlatformProvider({ value, children }: { value: PlatformValue; children: ReactNode }) {
  return <PlatformContext.Provider value={value}>{children}</PlatformContext.Provider>;
}

/** Returns a resolver turning (chatId, filename) into a tokenized loopback media URL. */
export function useMediaUrl(): (chatId: string, filename: string) => string {
  const { mediaOrigin } = useContext(PlatformContext);
  return (chatId, filename) => buildMediaUrl(chatId, filename, mediaOrigin);
}
