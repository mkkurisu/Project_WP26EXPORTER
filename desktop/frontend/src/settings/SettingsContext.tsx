import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from "react";
import { isLang, type Lang } from "../i18n";

export type ThemeId = "liquid-glass" | "amoled" | "obsidian" | "whatsapp-dark" | "light";
export const THEMES: readonly ThemeId[] = ["liquid-glass", "amoled", "obsidian", "whatsapp-dark", "light"];
export type OpenOrder = "oldest" | "latest";
export const PAGE_SIZES: readonly number[] = [50, 100, 150, 200, 300, 500];
export const ACCENT_PRESETS: readonly string[] = ["#7c5cff", "#3b82f6", "#22c55e", "#f59e0b", "#ef4444", "#ec4899", "#14b8a6"];

export interface Settings {
  theme: ThemeId;
  accent: string;
  lowEnd: boolean;
  lang: Lang;
  pageSize: number;
  defaultOpenOrder: OpenOrder;
}

const STORAGE_KEY = "nekoparse.settings";

function detectLang(): Lang {
  const nav = (navigator.language || "en").slice(0, 2).toLowerCase();
  return isLang(nav) ? nav : "en";
}

const DEFAULTS: Settings = {
  theme: "liquid-glass",
  accent: "#7c5cff",
  lowEnd: false,
  lang: "en",
  pageSize: 100,
  defaultOpenOrder: "oldest",
};

export const HEX_COLOR = /^#[0-9a-fA-F]{6}$/;

function loadSettings(): Settings {
  const base = { ...DEFAULTS, lang: detectLang() };
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (!raw) return base;
    const p = JSON.parse(raw) as Partial<Settings>;
    return {
      theme: THEMES.includes(p.theme as ThemeId) ? (p.theme as ThemeId) : base.theme,
      accent: typeof p.accent === "string" && HEX_COLOR.test(p.accent) ? p.accent : base.accent,
      lowEnd: p.lowEnd === true,
      lang: isLang(p.lang) ? p.lang : base.lang,
      pageSize: PAGE_SIZES.includes(p.pageSize ?? 0) ? (p.pageSize as number) : base.pageSize,
      defaultOpenOrder: p.defaultOpenOrder === "latest" ? "latest" : "oldest",
    };
  } catch {
    return base;
  }
}

interface SettingsValue {
  settings: Settings;
  update: (patch: Partial<Settings>) => void;
}

const SettingsContext = createContext<SettingsValue | null>(null);

export function SettingsProvider({ children }: { children: ReactNode }) {
  const [settings, setSettings] = useState<Settings>(loadSettings);

  useEffect(() => {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(settings));
    const root = document.documentElement;
    root.dataset.theme = settings.theme;
    root.dataset.lowEnd = settings.lowEnd ? "true" : "false";
    root.style.setProperty("--accent", settings.accent);
    root.lang = settings.lang;
  }, [settings]);

  const update = useCallback((patch: Partial<Settings>) => {
    setSettings((s) => ({ ...s, ...patch }));
  }, []);

  const value = useMemo(() => ({ settings, update }), [settings, update]);
  return <SettingsContext.Provider value={value}>{children}</SettingsContext.Provider>;
}

export function useSettings(): SettingsValue {
  const ctx = useContext(SettingsContext);
  if (!ctx) throw new Error("useSettings outside SettingsProvider");
  return ctx;
}
