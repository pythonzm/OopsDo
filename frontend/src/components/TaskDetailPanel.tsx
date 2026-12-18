import { useEffect, useState } from "react";
import {
  Bell,
  Check,
  Clock,
  ExternalLink,
  FolderPlus,
  Link2,
  Plus,
  Trash2,
  X,
} from "lucide-react";
import { fromLocalDateTimeInput, toLocalDateTimeInput } from "../lib/sortTasks";
import { useAppStore } from "../store/useAppStore";
import type { Priority, Task } from "../types";

interface TaskDetailPanelProps {
  task: Task;
}

const LEAD_OPTIONS = [
  { value: 0, label: "准点提醒" },
  { value: 5, label: "提前 5 分钟" },
  { value: 10, label: "提前 10 分钟" },
  { value: 15, label: "提前 15 分钟" },
  { value: 30, label: "提前 30 分钟" },
  { value: 60, label: "提前 1 小时" },
];

export function TaskDetailPanel({ task }: TaskDetailPanelProps) {
  const updateTask = useAppStore((s) => s.updateTask);
  const deleteTask = useAppStore((s) => s.deleteTask);
  const snoozeTask = useAppStore((s) => s.snoozeTask);
  const addSubtask = useAppStore((s) => s.addSubtask);
  const toggleSubtask = useAppStore((s) => s.toggleSubtask);
  const deleteSubtask = useAppStore((s) => s.deleteSubtask);
  const addTaskLink = useAppStore((s) => s.addTaskLink);
  const deleteTaskLink = useAppStore((s) => s.deleteTaskLink);
  const openLink = useAppStore((s) => s.openLink);
  const pickAndAttachFile = useAppStore((s) => s.pickAndAttachFile);

  const [title, setTitle] = useState(task.title);
  const [notes, setNotes] = useState(task.notes);
  const [dueLocal, setDueLocal] = useState(toLocalDateTimeInput(task.dueAt));
  const [newSubTitle, setNewSubTitle] = useState("");
  const [newLinkTarget, setNewLinkTarget] = useState("");

  useEffect(() => {
    setTitle(task.title);
    setNotes(task.notes);
    setDueLocal(toLocalDateTimeInput(task.dueAt));
  }, [task.id, task.title, task.notes, task.dueAt]);

  const commitTitle = () => {
    const trimmed = title.trim();
    if (trimmed && trimmed !== task.title) {
      void updateTask(task.id, { title: trimmed });
    } else {
      setTitle(task.title);
    }
  };

  const commitNotes = () => {
    if (notes !== task.notes) {
      void updateTask(task.id, { notes });
    }
  };

  const handleDueChange = (val: string) => {
    setDueLocal(val);
    const iso = fromLocalDateTimeInput(val);
    void updateTask(task.id, {
      dueAtSet: true,
      dueAt: iso,
      reminderEnabled: iso ? task.reminder.enabled || true : false,
    });
  };

  const handleAddSubtask = async () => {
    const trimmed = newSubTitle.trim();
    if (!trimmed) return;
    await addSubtask(task.id, trimmed);
    setNewSubTitle("");
  };

  const handleAddLink = async () => {
    const trimmed = newLinkTarget.trim();
    if (!trimmed) return;
    await addTaskLink(task.id, "", trimmed);
    setNewLinkTarget("");
  };

  const priorities: { value: Priority; label: string; active: string }[] = [
    { value: "high", label: "高", active: "bg-rose-500/25 text-rose-300 border-rose-400/50" },
    { value: "medium", label: "中", active: "bg-amber-500/25 text-amber-300 border-amber-400/50" },
    { value: "low", label: "低", active: "bg-slate-500/25 text-slate-300 border-slate-400/50" },
  ];

  const links = task.links ?? [];

  return (
    <div className="space-y-2.5 border-t border-[var(--border-subtle)] px-2.5 py-2.5 text-xs">
      {/* Editable Title */}
      <input
        value={title}
        onChange={(e) => setTitle(e.target.value)}
        onBlur={commitTitle}
        onKeyDown={(e) => {
          if (e.key === "Enter" && !e.nativeEvent.isComposing) {
            e.currentTarget.blur();
          }
        }}
        className="w-full rounded-md border border-[var(--border-subtle)] bg-transparent px-2 py-1 text-[13px] outline-none focus:border-[var(--accent)]"
      />

      {/* Priority */}
      <div className="flex items-center justify-between gap-2">
        <span className="text-[11px] text-[var(--text-secondary)]">优先级</span>
        <div className="flex gap-1">
          {priorities.map((p) => (
            <button
              key={p.value}
              type="button"
              onClick={() => void updateTask(task.id, { priority: p.value })}
              className={`rounded-md border px-2.5 py-0.5 text-[11px] transition-colors ${
                task.priority === p.value
                  ? p.active
                  : "border-[var(--border-subtle)] text-[var(--text-secondary)] hover:bg-[var(--panel-hover)]"
              }`}
            >
              {p.label}
            </button>
          ))}
        </div>
      </div>

      {/* Due & Reminder */}
      <div className="space-y-1.5 rounded-lg bg-black/10 p-2">
        <div className="flex items-center gap-1.5">
          <Clock className="h-3.5 w-3.5 shrink-0 text-[var(--text-secondary)]" />
          <input
            type="datetime-local"
            value={dueLocal}
            onChange={(e) => handleDueChange(e.target.value)}
            className="min-w-0 flex-1 rounded border border-[var(--border-subtle)] bg-transparent px-1.5 py-0.5 text-[11px] outline-none"
          />
          {dueLocal && (
            <button
              type="button"
              onClick={() => handleDueChange("")}
              title="清除截止时间"
              className="rounded p-1 text-[var(--text-muted)] hover:bg-[var(--panel-hover)] hover:text-rose-400"
            >
              <X className="h-3 w-3" />
            </button>
          )}
        </div>

        {task.dueAt && (
          <div className="flex flex-wrap items-center justify-between gap-1.5 pt-0.5">
            <label className="flex cursor-pointer items-center gap-1.5 text-[11px] text-[var(--text-secondary)]">
              <input
                type="checkbox"
                checked={task.reminder.enabled}
                onChange={(e) =>
                  void updateTask(task.id, { reminderEnabled: e.target.checked })
                }
                className="accent-sky-400"
              />
              <Bell className="h-3 w-3" />
              <span>系统通知提醒</span>
            </label>

            {task.reminder.enabled && (
              <div className="flex items-center gap-1.5">
                <select
                  value={task.reminder.leadMinutes}
                  onChange={(e) =>
                    void updateTask(task.id, { leadMinutes: Number(e.target.value) })
                  }
                  className="rounded border border-[var(--border-subtle)] bg-slate-900/80 px-1.5 py-0.5 text-[11px] text-slate-100 outline-none"
                >
                  {LEAD_OPTIONS.map((opt) => (
                    <option key={opt.value} value={opt.value}>
                      {opt.label}
                    </option>
                  ))}
                </select>
                <button
                  type="button"
                  onClick={() => void snoozeTask(task.id, 10)}
                  title="保持原截止时间不变，10 分钟后再次提醒"
                  className="rounded bg-[var(--accent-soft)] px-1.5 py-0.5 text-[10px] text-[var(--accent)] hover:opacity-90"
                >
                  延后10分
                </button>
              </div>
            )}
          </div>
        )}
      </div>

      {/* Links & Local File Attachments */}
      <div className="space-y-1">
        <div className="flex items-center justify-between">
          <span className="text-[11px] text-[var(--text-secondary)]">
            关联链接 / 本地文件（可直接拖入文件）
          </span>
          <button
            type="button"
            onClick={() => void pickAndAttachFile(task.id)}
            title="选择本地文件关联到此待办"
            className="inline-flex items-center gap-1 rounded px-1.5 py-0.5 text-[10px] text-[var(--accent)] hover:bg-[var(--accent-soft)]"
          >
            <FolderPlus className="h-3 w-3" />
            <span>选择文件</span>
          </button>
        </div>

        {links.map((lnk) => (
          <div
            key={lnk.id}
            className="flex items-center gap-1.5 rounded bg-[var(--panel-hover)]/70 px-1.5 py-1"
          >
            <Link2 className="h-3 w-3 shrink-0 text-[var(--accent)]" />
            <button
              type="button"
              onClick={() => void openLink(lnk.target)}
              title={lnk.target}
              className="flex min-w-0 flex-1 items-center gap-1 text-left text-[11px] text-[var(--accent)] hover:underline"
            >
              <span className="truncate">{lnk.label}</span>
              <ExternalLink className="h-2.5 w-2.5 shrink-0 opacity-70" />
            </button>
            <button
              type="button"
              onClick={() => void deleteTaskLink(task.id, lnk.id)}
              className="rounded p-0.5 text-[var(--text-muted)] hover:text-rose-400"
              title="移除关联"
            >
              <X className="h-3 w-3" />
            </button>
          </div>
        ))}

        <div className="flex items-center gap-1 rounded-md border border-dashed border-[var(--border-subtle)] px-1.5 py-1">
          <Link2 className="h-3 w-3 text-[var(--text-muted)]" />
          <input
            value={newLinkTarget}
            onChange={(e) => setNewLinkTarget(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter" && !e.nativeEvent.isComposing) {
                e.preventDefault();
                void handleAddLink();
              }
            }}
            placeholder="粘贴 https:// 链接或本地路径，按 Enter..."
            className="min-w-0 flex-1 bg-transparent text-[11px] outline-none placeholder:text-[var(--text-muted)]"
          />
        </div>
      </div>

      {/* Subtasks */}
      <div className="space-y-1">
        <div className="text-[11px] text-[var(--text-secondary)]">子任务</div>
        {task.subtasks.map((sub) => (
          <div
            key={sub.id}
            className="flex items-center gap-1.5 rounded px-1 py-0.5 hover:bg-[var(--panel-hover)]"
          >
            <button
              type="button"
              onClick={() => void toggleSubtask(task.id, sub.id, !sub.completed)}
              className={`flex h-3.5 w-3.5 shrink-0 items-center justify-center rounded border ${
                sub.completed
                  ? "border-[var(--accent)] bg-[var(--accent)] text-white"
                  : "border-[var(--text-muted)]"
              }`}
            >
              {sub.completed && <Check className="h-2.5 w-2.5" />}
            </button>
            <span
              className={`flex-1 break-words text-xs ${
                sub.completed ? "text-[var(--text-muted)] line-through" : ""
              }`}
            >
              {sub.title}
            </span>
            <button
              type="button"
              onClick={() => void deleteSubtask(task.id, sub.id)}
              className="rounded p-0.5 text-[var(--text-muted)] hover:text-rose-400"
              title="删除子任务"
            >
              <X className="h-3 w-3" />
            </button>
          </div>
        ))}

        <div className="flex items-center gap-1 rounded-md border border-dashed border-[var(--border-subtle)] px-1.5 py-1">
          <Plus className="h-3 w-3 text-[var(--text-muted)]" />
          <input
            value={newSubTitle}
            onChange={(e) => setNewSubTitle(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter" && !e.nativeEvent.isComposing) {
                e.preventDefault();
                void handleAddSubtask();
              }
            }}
            placeholder="添加子任务，按 Enter..."
            className="min-w-0 flex-1 bg-transparent text-xs outline-none placeholder:text-[var(--text-muted)]"
          />
        </div>
      </div>

      {/* Notes */}
      <div className="space-y-1">
        <div className="text-[11px] text-[var(--text-secondary)]">备注</div>
        <textarea
          rows={2}
          value={notes}
          onChange={(e) => setNotes(e.target.value)}
          onBlur={commitNotes}
          placeholder="记录补充说明..."
          className="thin-scroll w-full resize-y rounded-md border border-[var(--border-subtle)] bg-transparent px-2 py-1.5 text-xs leading-relaxed outline-none focus:border-[var(--accent)] placeholder:text-[var(--text-muted)]"
        />
      </div>

      {/* Footer Delete */}
      <div className="flex justify-end pt-0.5">
        <button
          type="button"
          onClick={() => void deleteTask(task.id)}
          className="inline-flex items-center gap-1 rounded-md px-2 py-1 text-[11px] text-rose-400 hover:bg-rose-500/15"
        >
          <Trash2 className="h-3 w-3" />
          <span>删除任务</span>
        </button>
      </div>
    </div>
  );
}
