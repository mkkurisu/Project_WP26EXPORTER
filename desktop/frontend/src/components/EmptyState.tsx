import { FileArchive, FolderOpen } from "lucide-react";
import brand from "../assets/nekoparse-brand.png";
import { useI18n } from "../i18n";
import type { ImportKind } from "../hooks/useChats";

interface Props {
  importing: boolean;
  onImport: (kind: ImportKind) => void;
}

export function EmptyState({ importing, onImport }: Props) {
  const { t } = useI18n();
  return (
    <div className="empty-state">
      <img className="brand-img" src={brand} alt={t("appName")} width={200} height={200} draggable={false} />
      <h1 className="empty-title">{t("empty.title")}</h1>
      <p className="empty-body">{t("empty.body")}</p>
      <div className="empty-actions">
        <button type="button" className="btn btn-primary" disabled={importing} onClick={() => onImport("zip")}>
          <FileArchive size={16} />
          <span>{t("sidebar.importZip")}</span>
        </button>
        <button type="button" className="btn" disabled={importing} onClick={() => onImport("folder")}>
          <FolderOpen size={16} />
          <span>{t("sidebar.importFolder")}</span>
        </button>
      </div>
    </div>
  );
}
