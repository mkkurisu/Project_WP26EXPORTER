import { useEffect, useState } from "react";
import { X } from "lucide-react";
import { LANGS, useI18n, type MessageKey } from "../../i18n";
import {
  ACCENT_PRESETS,
  HEX_COLOR,
  PAGE_SIZES,
  THEMES,
  useSettings,
  type OpenOrder,
  type ThemeId,
} from "../../settings/SettingsContext";

export function SettingsModal({ onClose }: { onClose: () => void }) {
  const { t } = useI18n();
  const { settings, update } = useSettings();
  const [draftAccent, setDraftAccent] = useState(settings.accent);

  useEffect(() => {
    setDraftAccent(settings.accent);
  }, [settings.accent]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => e.key === "Escape" && onClose();
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onClose]);

  const applyCustomAccent = () => {
    if (HEX_COLOR.test(draftAccent)) update({ accent: draftAccent });
  };

  return (
    <div className="modal-backdrop" onClick={onClose}>
      <div className="modal glass settings-modal" role="dialog" aria-modal="true" onClick={(e) => e.stopPropagation()}>
        <div className="modal-head">
          <h2 className="modal-title">{t("settings.title")}</h2>
          <button type="button" className="icon-btn" aria-label={t("common.close")} onClick={onClose}>
            <X size={18} />
          </button>
        </div>

        <div className="settings-body">
          <div className="setting-group">
            <label className="setting-label" htmlFor="set-theme">{t("settings.theme")}</label>
            <select
              id="set-theme"
              className="input"
              value={settings.theme}
              onChange={(e) => update({ theme: e.target.value as ThemeId })}
            >
              {THEMES.map((id) => (
                <option key={id} value={id}>
                  {t(`settings.theme.${id}` as MessageKey)}
                </option>
              ))}
            </select>
          </div>

          <div className="setting-group">
            <span className="setting-label">{t("settings.accent")}</span>
            <div className="swatch-row">
              {ACCENT_PRESETS.map((c) => (
                <button
                  key={c}
                  type="button"
                  className={`swatch ${settings.accent.toLowerCase() === c.toLowerCase() ? "active" : ""}`}
                  style={{ background: c }}
                  aria-label={c}
                  onClick={() => update({ accent: c })}
                />
              ))}
            </div>
            <div className="accent-custom">
              <label className="setting-hint" htmlFor="set-accent-custom">{t("settings.accentCustom")}</label>
              <input
                id="set-accent-custom"
                type="color"
                className="color-input"
                value={HEX_COLOR.test(draftAccent) ? draftAccent : settings.accent}
                onChange={(e) => setDraftAccent(e.target.value)}
              />
              <button
                type="button"
                className="btn btn-primary"
                disabled={draftAccent.toLowerCase() === settings.accent.toLowerCase()}
                onClick={applyCustomAccent}
              >
                {t("settings.apply")}
              </button>
            </div>
          </div>

          <div className="setting-group setting-toggle">
            <div>
              <label className="setting-label" htmlFor="set-lowend">{t("settings.lowEnd")}</label>
              <p className="setting-hint">{t("settings.lowEndHint")}</p>
            </div>
            <input
              id="set-lowend"
              type="checkbox"
              className="checkbox"
              checked={settings.lowEnd}
              onChange={(e) => update({ lowEnd: e.target.checked })}
            />
          </div>

          <div className="setting-group">
            <label className="setting-label" htmlFor="set-lang">{t("settings.language")}</label>
            <select
              id="set-lang"
              className="input"
              value={settings.lang}
              onChange={(e) => update({ lang: e.target.value as (typeof LANGS)[number] })}
            >
              {LANGS.map((l) => (
                <option key={l} value={l}>
                  {t(`lang.${l}` as MessageKey)}
                </option>
              ))}
            </select>
          </div>

          <div className="setting-group">
            <label className="setting-label" htmlFor="set-pagesize">{t("settings.pageSize")}</label>
            <select
              id="set-pagesize"
              className="input"
              value={settings.pageSize}
              onChange={(e) => update({ pageSize: Number(e.target.value) })}
            >
              {PAGE_SIZES.map((n) => (
                <option key={n} value={n}>{n}</option>
              ))}
            </select>
          </div>

          <div className="setting-group">
            <label className="setting-label" htmlFor="set-openorder">{t("settings.defaultOpen")}</label>
            <p className="setting-hint">{t("settings.defaultOpenHint")}</p>
            <select
              id="set-openorder"
              className="input"
              value={settings.defaultOpenOrder}
              onChange={(e) => update({ defaultOpenOrder: e.target.value as OpenOrder })}
            >
              <option value="oldest">{t("settings.open.oldest")}</option>
              <option value="latest">{t("settings.open.latest")}</option>
            </select>
          </div>
        </div>
      </div>
    </div>
  );
}
