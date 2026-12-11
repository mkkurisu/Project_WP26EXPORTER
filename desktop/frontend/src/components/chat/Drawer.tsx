import type { ReactNode } from "react";
import { X } from "lucide-react";
import { useI18n } from "../../i18n";

interface Props {
  title: string;
  onClose: () => void;
  children: ReactNode;
}

/** Single clean drawer header (title + close X only — no duplicate icon strip). */
export function Drawer({ title, onClose, children }: Props) {
  const { t } = useI18n();
  return (
    <aside className="drawer glass" aria-label={title}>
      <div className="drawer-head">
        <h2 className="drawer-title">{title}</h2>
        <button type="button" className="icon-btn" aria-label={t("common.close")} onClick={onClose}>
          <X size={17} />
        </button>
      </div>
      <div className="drawer-body">{children}</div>
    </aside>
  );
}
