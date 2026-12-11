import { createContext, useCallback, useContext, useMemo, type ReactNode } from "react";
import { en, type MessageKey, type Messages } from "./en";
import { tr } from "./tr";
import { de } from "./de";

export type Lang = "tr" | "en" | "de";
export const LANGS: readonly Lang[] = ["tr", "en", "de"];

const DICTS: Record<Lang, Messages> = { tr, en, de };

export type TFunc = (key: MessageKey, vars?: Record<string, string | number>) => string;

interface I18nValue {
  lang: Lang;
  t: TFunc;
  locale: string;
}

const LOCALES: Record<Lang, string> = { tr: "tr-TR", en: "en-US", de: "de-DE" };

const I18nContext = createContext<I18nValue | null>(null);

export function I18nProvider({ lang, children }: { lang: Lang; children: ReactNode }) {
  const t = useCallback<TFunc>(
    (key, vars) => {
      let text: string = DICTS[lang][key] ?? en[key];
      if (vars) {
        for (const [k, v] of Object.entries(vars)) text = text.split(`{${k}}`).join(String(v));
      }
      return text;
    },
    [lang],
  );
  const value = useMemo(() => ({ lang, t, locale: LOCALES[lang] }), [lang, t]);
  return <I18nContext.Provider value={value}>{children}</I18nContext.Provider>;
}

export function useI18n(): I18nValue {
  const ctx = useContext(I18nContext);
  if (!ctx) throw new Error("useI18n outside I18nProvider");
  return ctx;
}

export function isLang(v: unknown): v is Lang {
  return typeof v === "string" && (LANGS as readonly string[]).includes(v);
}

export type { MessageKey };
