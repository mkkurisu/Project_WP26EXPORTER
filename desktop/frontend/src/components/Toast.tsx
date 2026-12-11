import { useEffect } from "react";
import { X } from "lucide-react";
import { useI18n } from "../i18n";

export function Toast({ message, onDismiss }: { message: string; onDismiss: () => void }) {
  const { t } = useI18n();
  useEffect(() => {
    const id = window.setTimeout(onDismiss, 5000);
    return () => window.clearTimeout(id);
  }, [message, onDismiss]);

  return (
    <div className="toast glass" role="status">
      <span>{message}</span>
      <button type="button" className="icon-btn" aria-label={t("common.close")} onClick={onDismiss}>
        <X size={14} />
      </button>
    </div>
  );
}
