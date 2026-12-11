import type { ImportProgress } from "../api/types";
import { useI18n, type MessageKey } from "../i18n";

const STAGES = ["preparing", "copying", "extracting", "parsing", "indexing", "done"] as const;

function stageKey(stage: string | undefined): MessageKey {
  const s = STAGES.find((x) => x === stage) ?? "preparing";
  return `import.stage.${s}`;
}

export function ImportProgressBanner({ progress }: { progress: ImportProgress | null }) {
  const { t } = useI18n();
  const pct = progress && progress.total > 0 ? Math.min(100, Math.round((progress.current / progress.total) * 100)) : null;

  return (
    <div className="import-banner glass" role="status" aria-live="polite">
      <div className="import-banner-row">
        <strong>{t("import.title")}</strong>
        <span className="import-stage">{t(stageKey(progress?.stage))}</span>
        {pct !== null && <span className="import-pct">{pct}%</span>}
      </div>
      <div className={`progress ${pct === null ? "indeterminate" : ""}`}>
        <div className="progress-fill" style={{ width: pct === null ? "35%" : `${pct}%` }} />
      </div>
    </div>
  );
}
