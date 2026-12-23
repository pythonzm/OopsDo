import { useSortable } from "@dnd-kit/sortable";
import { CSS } from "@dnd-kit/utilities";
import {
  Bell,
  BellRing,
  Bot,
  Check,
  FileText,
  GripVertical,
  Link2,
  ListChecks,
  Repeat,
  Timer,
} from "lucide-react";
import { formatRecurrenceLabel, useT } from "../lib/i18n";
import { formatDueShort, formatTimeShort } from "../lib/sortTasks";
import { useAppStore } from "../store/useAppStore";
import type { Priority, Task } from "../types";
import { TaskDetailPanel } from "./TaskDetailPanel";

interface TaskRowProps {
  task: Task;
  draggable: boolean;
  listBadge?: string;
}

const PRIORITY_BAR: Record<Priority, string> = {
  high: "bg-rose-500",
  medium: "bg-amber-400",
  low: "bg-slate-400/60",
};

export function TaskRow({ task, draggable, listBadge }: TaskRowProps) {
  const { t, locale } = useT();
  const expandedTaskId = useAppStore((s) => s.expandedTaskId);
  const setExpandedTaskId = useAppStore((s) => s.setExpandedTaskId);
  const setTaskCompleted = useAppStore((s) => s.setTaskCompleted);
  const openLink = useAppStore((s) => s.openLink);
  const focus = useAppStore((s) => s.focus);
  const startFocus = useAppStore((s) => s.startFocus);

  const isExpanded = expandedTaskId === task.id;
  const isFocusingThis = focus.active && focus.taskId === task.id && !focus.finished;
  const dueInfo = formatDueShort(task.dueAt, locale);
  const repeatMins = task.reminder.enabled ? (task.reminder.repeatMinutes ?? 0) : 0;
  const nextRemindTime = repeatMins > 0 ? formatTimeShort(task.reminder.remindAt) : "";
  const recurrenceLabel = formatRecurrenceLabel(locale, task.recurrence);
  const hasRecurrence = Boolean(recurrenceLabel);
  const subDone = task.subtasks.filter((s) => s.completed).length;
  const subTotal = task.subtasks.length;
  const links = task.links ?? [];
  const hasNotes = task.notes.trim().length > 0;
  const agentState = task.agentState ?? "";

  const {
    attributes,
    listeners,
    setNodeRef,
    transform,
    transition,
    isDragging,
  } = useSortable({ id: task.id, disabled: !draggable });

  const style = {
    transform: CSS.Transform.toString(transform),
    transition,
  };

  const priorityTitle =
    task.priority === "high"
      ? t("priority.highFull")
      : task.priority === "medium"
        ? t("priority.mediumFull")
        : t("priority.lowFull");

  return (
    <div
      ref={setNodeRef}
      style={style}
      className={`group rounded-lg border transition-colors ${
        isDragging
          ? "z-20 border-[var(--accent)] bg-[var(--panel-hover)] opacity-90 shadow-lg"
          : isExpanded
            ? "border-[var(--accent)]/60 bg-[var(--panel-elevated)]"
            : agentState === "needs_input"
              ? "border-amber-400/45 bg-amber-500/8 hover:border-amber-400/70"
              : "border-transparent bg-[var(--panel-elevated)]/65 hover:border-[var(--border-subtle)] hover:bg-[var(--panel-hover)]"
      }`}
    >
      <div className="flex items-start gap-1.5 px-2 py-2">
        <span
          className={`mt-1 h-4 w-[3px] shrink-0 rounded-full ${PRIORITY_BAR[task.priority]}`}
          title={priorityTitle}
        />

        {draggable && (
          <button
            type="button"
            {...attributes}
            {...listeners}
            title={t("task.dragTitle")}
            className="mt-0.5 flex h-5 w-4 shrink-0 cursor-grab items-center justify-center text-[var(--text-muted)] opacity-0 transition-opacity group-hover:opacity-100 active:cursor-grabbing"
          >
            <GripVertical className="h-3.5 w-3.5" />
          </button>
        )}

        <button
          type="button"
          onClick={(e) => {
            e.stopPropagation();
            void setTaskCompleted(task.id, !task.completed);
          }}
          title={t("task.completeTitle")}
          className="mt-0.5 flex h-4 w-4 shrink-0 items-center justify-center rounded border border-[var(--text-muted)] transition-colors hover:border-[var(--accent)] hover:bg-[var(--accent-soft)]"
        >
          {task.completed && <Check className="h-3 w-3 text-[var(--accent)]" />}
        </button>

        <div
          onClick={() => setExpandedTaskId(isExpanded ? null : task.id)}
          className="min-w-0 flex-1 cursor-pointer"
        >
          <div className="flex items-start gap-1">
            <div className="min-w-0 flex-1 break-words text-[13px] leading-snug text-[var(--text-primary)]">
              {task.title}
            </div>

            {!task.completed && (
              <button
                type="button"
                onClick={(e) => {
                  e.stopPropagation();
                  startFocus(task.id, task.title, 25, "work");
                }}
                title={isFocusingThis ? t("task.focusing") : t("task.startFocus")}
                className={`mt-0.5 flex h-5 w-5 shrink-0 items-center justify-center rounded transition-opacity ${
                  isFocusingThis
                    ? "bg-sky-500/20 text-sky-400 opacity-100"
                    : "text-[var(--text-muted)] opacity-0 hover:bg-[var(--accent-soft)] hover:text-[var(--accent)] group-hover:opacity-100"
                }`}
              >
                <Timer className={`h-3 w-3 ${isFocusingThis ? "animate-pulse" : ""}`} />
              </button>
            )}
          </div>

          {(listBadge ||
            dueInfo ||
            repeatMins > 0 ||
            hasRecurrence ||
            agentState ||
            subTotal > 0 ||
            hasNotes ||
            links.length > 0 ||
            task.reminder.snoozedUntil) && (
            <div className="mt-1 flex flex-wrap items-center gap-1.5 text-[11px] text-[var(--text-secondary)]">
              {agentState === "working" && (
                <span className="inline-flex items-center gap-1 rounded bg-sky-500/20 px-1.5 py-0.5 text-[10px] font-medium text-sky-300">
                  <span className="h-1.5 w-1.5 animate-pulse rounded-full bg-sky-400" />
                  <Bot className="h-2.5 w-2.5" />
                  <span>
                    {task.agentSource ? `${task.agentSource} · ` : ""}
                    {t("task.agentWorking")}
                  </span>
                </span>
              )}

              {agentState === "needs_input" && (
                <span className="inline-flex items-center gap-1 rounded bg-amber-500/25 px-1.5 py-0.5 text-[10px] font-medium text-amber-300">
                  <span className="h-1.5 w-1.5 animate-pulse rounded-full bg-amber-400" />
                  <Bot className="h-2.5 w-2.5" />
                  <span>
                    {task.agentSource ? `${task.agentSource} · ` : ""}
                    {t("task.agentNeedsInput")}
                  </span>
                </span>
              )}

              {listBadge && (
                <span className="rounded bg-[var(--panel-hover)] px-1.5 py-0.5 text-[10px] text-[var(--text-muted)]">
                  {listBadge}
                </span>
              )}

              {dueInfo && (
                <span
                  title={
                    repeatMins > 0
                      ? t("task.naggingTitle", { minutes: repeatMins })
                      : recurrenceLabel || undefined
                  }
                  className={`inline-flex items-center gap-1 rounded px-1.5 py-0.5 ${
                    dueInfo.overdue
                      ? "bg-rose-500/18 text-rose-400"
                      : "bg-[var(--panel-hover)] text-[var(--text-secondary)]"
                  }`}
                >
                  {task.reminder.enabled &&
                    (repeatMins > 0 ? (
                      <BellRing className="h-2.5 w-2.5" />
                    ) : (
                      <Bell className="h-2.5 w-2.5" />
                    ))}
                  <span>{dueInfo.label}</span>
                  {repeatMins > 0 && (
                    <span className="text-[10px] opacity-85">
                      · {t("task.repeatShort", { minutes: repeatMins })}
                    </span>
                  )}
                  {hasRecurrence && <Repeat className="h-2.5 w-2.5 opacity-80" />}
                </span>
              )}

              {!dueInfo && repeatMins > 0 && (
                <span
                  title={t("task.intervalTitle", { minutes: repeatMins })}
                  className="inline-flex items-center gap-1 rounded bg-sky-500/15 px-1.5 py-0.5 text-[10px] text-sky-400"
                >
                  <BellRing className="h-2.5 w-2.5" />
                  <span>
                    {t("task.repeatShort", { minutes: repeatMins })}
                    {nextRemindTime ? ` · ${nextRemindTime}` : ""}
                  </span>
                </span>
              )}

              {!dueInfo && hasRecurrence && (
                <span
                  title={recurrenceLabel}
                  className="inline-flex items-center gap-1 rounded bg-[var(--panel-hover)] px-1.5 py-0.5 text-[10px] text-[var(--text-secondary)]"
                >
                  <Repeat className="h-2.5 w-2.5" />
                  <span>{recurrenceLabel}</span>
                </span>
              )}

              {task.reminder.snoozedUntil && !task.reminder.notifiedAt && (
                <span className="rounded bg-sky-500/15 px-1.5 py-0.5 text-[10px] text-sky-400">
                  {t("task.snoozed")}
                </span>
              )}

              {links.length > 0 && (
                <button
                  type="button"
                  onClick={(e) => {
                    e.stopPropagation();
                    void openLink(links[0].target);
                  }}
                  title={t("task.openLinkTitle", { target: links[0].target })}
                  className="inline-flex max-w-[140px] items-center gap-1 rounded bg-[var(--accent-soft)] px-1.5 py-0.5 text-[10px] text-[var(--accent)] hover:opacity-85"
                >
                  <Link2 className="h-2.5 w-2.5 shrink-0" />
                  <span className="truncate">
                    {links[0].label}
                    {links.length > 1 ? ` +${links.length - 1}` : ""}
                  </span>
                </button>
              )}

              {subTotal > 0 && (
                <span className="inline-flex items-center gap-0.5 text-[var(--text-muted)]">
                  <ListChecks className="h-3 w-3" />
                  <span>
                    {subDone}/{subTotal}
                  </span>
                </span>
              )}

              {hasNotes && (
                <span
                  className="inline-flex items-center text-[var(--text-muted)]"
                  title={t("task.hasNotes")}
                >
                  <FileText className="h-3 w-3" />
                </span>
              )}
            </div>
          )}
        </div>
      </div>

      {isExpanded && <TaskDetailPanel task={task} />}
    </div>
  );
}
