import { CalendarArrowUp } from "lucide-react";
import { useT } from "../lib/i18n";
import { useAppStore } from "../store/useAppStore";

interface OverdueBarProps {
  listId: string;
  count: number;
}

export function OverdueBar({ listId, count }: OverdueBarProps) {
  const { t } = useT();
  const rescheduleOverdue = useAppStore((s) => s.rescheduleOverdue);

  if (count <= 0) return null;

  return (
    <div className="mx-2.5 mt-1.5 flex shrink-0 items-center justify-between gap-2 rounded-lg border border-rose-500/30 bg-rose-500/12 px-2.5 py-1.5 text-[11px]">
      <div className="flex min-w-0 items-center gap-1.5 text-rose-300">
        <CalendarArrowUp className="h-3.5 w-3.5 shrink-0 text-rose-400" />
        <span className="truncate font-medium">{t("overdue.summary", { count })}</span>
      </div>
      <div className="flex shrink-0 items-center gap-1">
        <button
          type="button"
          onClick={() => void rescheduleOverdue(listId, "today")}
          className="rounded bg-rose-500/25 px-1.5 py-0.5 text-[10px] font-medium text-rose-200 transition-colors hover:bg-rose-500/40"
        >
          {t("overdue.toToday")}
        </button>
        <button
          type="button"
          onClick={() => void rescheduleOverdue(listId, "tomorrow")}
          className="rounded bg-white/10 px-1.5 py-0.5 text-[10px] text-[var(--text-secondary)] transition-colors hover:bg-white/20 hover:text-[var(--text-primary)]"
        >
          {t("overdue.toTomorrow")}
        </button>
      </div>
    </div>
  );
}
