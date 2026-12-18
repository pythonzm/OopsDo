import { useSortable } from "@dnd-kit/sortable";
import { CSS } from "@dnd-kit/utilities";
import {
  Bell,
  Check,
  FileText,
  GripVertical,
  Link2,
  ListChecks,
} from "lucide-react";
import { formatDueShort } from "../lib/sortTasks";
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
  const expandedTaskId = useAppStore((s) => s.expandedTaskId);
  const setExpandedTaskId = useAppStore((s) => s.setExpandedTaskId);
  const setTaskCompleted = useAppStore((s) => s.setTaskCompleted);
  const openLink = useAppStore((s) => s.openLink);

  const isExpanded = expandedTaskId === task.id;
  const dueInfo = formatDueShort(task.dueAt);
  const subDone = task.subtasks.filter((s) => s.completed).length;
  const subTotal = task.subtasks.length;
  const links = task.links ?? [];
  const hasNotes = task.notes.trim().length > 0;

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

  return (
    <div
      ref={setNodeRef}
      style={style}
      className={`group rounded-lg border transition-colors ${
        isDragging
          ? "z-20 border-[var(--accent)] bg-[var(--panel-hover)] opacity-90 shadow-lg"
          : isExpanded
            ? "border-[var(--accent)]/60 bg-[var(--panel-elevated)]"
            : "border-transparent bg-[var(--panel-elevated)]/65 hover:border-[var(--border-subtle)] hover:bg-[var(--panel-hover)]"
      }`}
    >
      <div className="flex items-start gap-1.5 px-2 py-2">
        <span
          className={`mt-1 h-4 w-[3px] shrink-0 rounded-full ${PRIORITY_BAR[task.priority]}`}
          title={
            task.priority === "high"
              ? "高优先级"
              : task.priority === "medium"
                ? "中优先级"
                : "低优先级"
          }
        />

        {draggable && (
          <button
            type="button"
            {...attributes}
            {...listeners}
            title="拖拽排序"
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
          title="标为完成"
          className="mt-0.5 flex h-4 w-4 shrink-0 items-center justify-center rounded border border-[var(--text-muted)] transition-colors hover:border-[var(--accent)] hover:bg-[var(--accent-soft)]"
        >
          {task.completed && <Check className="h-3 w-3 text-[var(--accent)]" />}
        </button>

        <div
          onClick={() => setExpandedTaskId(isExpanded ? null : task.id)}
          className="min-w-0 flex-1 cursor-pointer"
        >
          <div className="break-words text-[13px] leading-snug text-[var(--text-primary)]">
            {task.title}
          </div>

          {(listBadge ||
            dueInfo ||
            subTotal > 0 ||
            hasNotes ||
            links.length > 0 ||
            task.reminder.snoozedUntil) && (
            <div className="mt-1 flex flex-wrap items-center gap-1.5 text-[11px] text-[var(--text-secondary)]">
              {listBadge && (
                <span className="rounded bg-[var(--panel-hover)] px-1.5 py-0.5 text-[10px] text-[var(--text-muted)]">
                  {listBadge}
                </span>
              )}

              {dueInfo && (
                <span
                  className={`inline-flex items-center gap-1 rounded px-1.5 py-0.5 ${
                    dueInfo.overdue
                      ? "bg-rose-500/18 text-rose-400"
                      : "bg-[var(--panel-hover)] text-[var(--text-secondary)]"
                  }`}
                >
                  {task.reminder.enabled && <Bell className="h-2.5 w-2.5" />}
                  <span>{dueInfo.label}</span>
                </span>
              )}

              {task.reminder.snoozedUntil && !task.reminder.notifiedAt && (
                <span className="rounded bg-sky-500/15 px-1.5 py-0.5 text-[10px] text-sky-400">
                  已延后提醒
                </span>
              )}

              {links.length > 0 && (
                <button
                  type="button"
                  onClick={(e) => {
                    e.stopPropagation();
                    void openLink(links[0].target);
                  }}
                  title={`点击打开：${links[0].target}`}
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
                <span className="inline-flex items-center text-[var(--text-muted)]" title="含备注">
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
