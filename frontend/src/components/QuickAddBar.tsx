import { useEffect, useRef, useState } from "react";
import { Bell, CalendarClock, Plus } from "lucide-react";
import { fromLocalDateTimeInput, toLocalDateTimeInput } from "../lib/sortTasks";
import { useAppStore } from "../store/useAppStore";
import type { Priority } from "../types";

interface QuickAddBarProps {
  listId: string;
}

const PRIORITY_CYCLE: Priority[] = ["medium", "high", "low"];
const PRIORITY_META: Record<Priority, { label: string; dot: string }> = {
  high: { label: "高优先级", dot: "bg-rose-500" },
  medium: { label: "中优先级", dot: "bg-amber-400" },
  low: { label: "低优先级", dot: "bg-slate-400" },
};

export function QuickAddBar({ listId }: QuickAddBarProps) {
  const createTask = useAppStore((s) => s.createTask);
  const focusTick = useAppStore((s) => s.quickAddFocusTick);
  const inputRef = useRef<HTMLInputElement>(null);

  const [title, setTitle] = useState("");
  const [priority, setPriority] = useState<Priority>("medium");
  const [dueLocal, setDueLocal] = useState("");
  const [remind, setRemind] = useState(true);
  const [showSchedule, setShowSchedule] = useState(false);

  useEffect(() => {
    if (focusTick > 0) {
      inputRef.current?.focus();
      inputRef.current?.select();
    }
  }, [focusTick]);

  const cyclePriority = () => {
    const idx = PRIORITY_CYCLE.indexOf(priority);
    setPriority(PRIORITY_CYCLE[(idx + 1) % PRIORITY_CYCLE.length]);
  };

  const setQuickDue = (offsetMinutes?: number, preset?: "today18" | "tomorrow9") => {
    const d = new Date();
    if (offsetMinutes !== undefined) {
      d.setMinutes(d.getMinutes() + offsetMinutes);
    } else if (preset === "today18") {
      d.setHours(18, 0, 0, 0);
      if (d.getTime() <= Date.now()) d.setDate(d.getDate() + 1);
    } else if (preset === "tomorrow9") {
      d.setDate(d.getDate() + 1);
      d.setHours(9, 0, 0, 0);
    }
    setDueLocal(toLocalDateTimeInput(d.toISOString()));
    setRemind(true);
  };

  const submit = async () => {
    const trimmed = title.trim();
    if (!trimmed) return;
    const dueIso = fromLocalDateTimeInput(dueLocal);
    await createTask({
      listId,
      title: trimmed,
      priority,
      notes: "",
      dueAt: dueIso,
      reminderEnabled: Boolean(dueIso && remind),
      leadMinutes: 0,
    });
    setTitle("");
    setDueLocal("");
    setPriority("medium");
    setShowSchedule(false);
    inputRef.current?.focus();
  };

  return (
    <div className="shrink-0 border-b border-[var(--border-subtle)] px-2.5 py-2">
      <div className="flex items-center gap-1.5 rounded-lg border border-[var(--border-subtle)] bg-[var(--panel-elevated)] px-2 py-1.5 focus-within:border-[var(--accent)]">
        <button
          type="button"
          onClick={cyclePriority}
          title={`${PRIORITY_META[priority].label}（点击切换）`}
          className="flex h-5 w-5 shrink-0 items-center justify-center rounded hover:bg-[var(--panel-hover)]"
        >
          <span className={`h-2.5 w-2.5 rounded-full ${PRIORITY_META[priority].dot}`} />
        </button>

        <input
          ref={inputRef}
          value={title}
          onChange={(e) => setTitle(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === "Enter" && !e.nativeEvent.isComposing) {
              e.preventDefault();
              void submit();
            }
          }}
          placeholder="记录一条待办，按 Enter 添加..."
          className="min-w-0 flex-1 bg-transparent text-[13px] outline-none placeholder:text-[var(--text-muted)]"
        />

        <button
          type="button"
          onClick={() => setShowSchedule((v) => !v)}
          title="设置截止时间与提醒"
          className={`flex h-6 w-6 shrink-0 items-center justify-center rounded-md transition-colors ${
            dueLocal || showSchedule
              ? "bg-[var(--accent-soft)] text-[var(--accent)]"
              : "text-[var(--text-secondary)] hover:bg-[var(--panel-hover)]"
          }`}
        >
          <CalendarClock className="h-3.5 w-3.5" />
        </button>

        <button
          type="button"
          onClick={() => void submit()}
          disabled={!title.trim()}
          title="添加任务"
          className="flex h-6 w-6 shrink-0 items-center justify-center rounded-md bg-[var(--accent)] text-white transition-opacity disabled:opacity-35"
        >
          <Plus className="h-3.5 w-3.5" />
        </button>
      </div>

      {showSchedule && (
        <div className="mt-1.5 flex flex-wrap items-center gap-1.5 rounded-lg bg-[var(--panel-elevated)] px-2 py-1.5 text-[11px]">
          <button
            type="button"
            onClick={() => setQuickDue(30)}
            className="rounded bg-[var(--panel-hover)] px-1.5 py-0.5 hover:text-[var(--accent)]"
          >
            30分钟后
          </button>
          <button
            type="button"
            onClick={() => setQuickDue(undefined, "today18")}
            className="rounded bg-[var(--panel-hover)] px-1.5 py-0.5 hover:text-[var(--accent)]"
          >
            今天 18:00
          </button>
          <button
            type="button"
            onClick={() => setQuickDue(undefined, "tomorrow9")}
            className="rounded bg-[var(--panel-hover)] px-1.5 py-0.5 hover:text-[var(--accent)]"
          >
            明天 09:00
          </button>
          <input
            type="datetime-local"
            value={dueLocal}
            onChange={(e) => setDueLocal(e.target.value)}
            className="min-w-[140px] flex-1 rounded border border-[var(--border-subtle)] bg-transparent px-1.5 py-0.5 text-[11px] outline-none"
          />
          <button
            type="button"
            onClick={() => setRemind((r) => !r)}
            className={`flex items-center gap-1 rounded px-1.5 py-0.5 ${
              remind ? "bg-[var(--accent-soft)] text-[var(--accent)]" : "text-[var(--text-muted)]"
            }`}
            title="到点发送 Windows 通知"
          >
            <Bell className="h-3 w-3" />
            <span>{remind ? "提醒开" : "不提醒"}</span>
          </button>
          {dueLocal && (
            <button
              type="button"
              onClick={() => setDueLocal("")}
              className="text-[var(--text-muted)] hover:text-rose-400"
            >
              清除
            </button>
          )}
        </div>
      )}
    </div>
  );
}
