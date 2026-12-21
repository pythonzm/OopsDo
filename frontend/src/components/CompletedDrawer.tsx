import { useState } from "react";
import { Check, ChevronDown, ChevronRight, Trash2 } from "lucide-react";
import { useT } from "../lib/i18n";
import { useAppStore } from "../store/useAppStore";
import type { Task } from "../types";

interface CompletedDrawerProps {
  listId: string;
  tasks: Task[];
}

export function CompletedDrawer({ listId, tasks }: CompletedDrawerProps) {
  const { t } = useT();
  const [open, setOpen] = useState(false);
  const setTaskCompleted = useAppStore((s) => s.setTaskCompleted);
  const deleteTask = useAppStore((s) => s.deleteTask);
  const clearCompleted = useAppStore((s) => s.clearCompleted);

  if (tasks.length === 0) return null;

  return (
    <div className="mt-3 border-t border-[var(--border-subtle)] pt-2">
      <div className="flex items-center justify-between px-1">
        <button
          type="button"
          onClick={() => setOpen((v) => !v)}
          className="flex items-center gap-1 text-[11px] font-medium text-[var(--text-secondary)] hover:text-[var(--text-primary)]"
        >
          {open ? (
            <ChevronDown className="h-3.5 w-3.5" />
          ) : (
            <ChevronRight className="h-3.5 w-3.5" />
          )}
          <span>{t("completed.header", { count: tasks.length })}</span>
        </button>

        {open && (
          <button
            type="button"
            onClick={() => void clearCompleted(listId)}
            className="rounded px-1.5 py-0.5 text-[11px] text-rose-400/85 hover:bg-rose-500/15 hover:text-rose-400"
          >
            {t("completed.clear")}
          </button>
        )}
      </div>

      {open && (
        <div className="mt-1.5 flex flex-col gap-1">
          {tasks.map((task) => {
            const subTotal = task.subtasks.length;
            const subDone = task.subtasks.filter((s) => s.completed).length;
            return (
              <div
                key={task.id}
                className="group flex items-center gap-2 rounded-lg px-2 py-1.5 hover:bg-[var(--panel-hover)]"
              >
                <button
                  type="button"
                  onClick={() => void setTaskCompleted(task.id, false)}
                  title={t("completed.restoreTitle")}
                  className="flex h-4 w-4 shrink-0 items-center justify-center rounded border border-[var(--accent)]/60 bg-[var(--accent)]/25 text-[var(--accent)]"
                >
                  <Check className="h-3 w-3" />
                </button>
                <span className="min-w-0 flex-1 truncate text-xs text-[var(--text-muted)] line-through">
                  {task.title}
                </span>
                {subTotal > 0 && (
                  <span className="text-[10px] text-[var(--text-muted)]">
                    {subDone}/{subTotal}
                  </span>
                )}
                <button
                  type="button"
                  onClick={() => void deleteTask(task.id)}
                  title={t("completed.deleteForever")}
                  className="rounded p-0.5 text-[var(--text-muted)] opacity-0 hover:text-rose-400 group-hover:opacity-100"
                >
                  <Trash2 className="h-3 w-3" />
                </button>
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
}
