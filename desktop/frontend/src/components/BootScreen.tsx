import brand from "../assets/nekoparse-brand.png";
import { useI18n } from "../i18n";

export function BootScreen() {
  const { t } = useI18n();
  return (
    <div className="boot-screen" role="status" aria-live="polite">
      <img className="brand-img boot-img" src={brand} alt={t("appName")} width={160} height={160} draggable={false} />
      <span className="boot-text">{t("boot.loading")}</span>
    </div>
  );
}
