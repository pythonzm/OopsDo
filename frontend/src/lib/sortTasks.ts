import type { Priority, SortMode, Task } from "../types";

const PRIORITY_RANK: Record<Priority, number> = {
  high: 0,
  medium: 1,
  low: 2,
};

function compareDue(a?: string | null, b?: string | null): number {
  if (!a && !b) return 0;
  if (!a) return 1;
  if (!b) return -1;
  return new Date(a).getTime() - new Date(b).getTime();
}

export function sortActiveTasks(tasks: Task[], mode: SortMode): Task[] {
  const copy = [...tasks];
  copy.sort((a, b) => {
    if (mode === "priority") {
      const pr = PRIORITY_RANK[a.priority] - PRIORITY_RANK[b.priority];
      if (pr !== 0) return pr;
      const due = compareDue(a.dueAt, b.dueAt);
      if (due !== 0) return due;
      if (a.order !== b.order) return a.order - b.order;
      return a.createdAt.localeCompare(b.createdAt);
    }
    if (mode === "dueTime") {
      const due = compareDue(a.dueAt, b.dueAt);
      if (due !== 0) return due;
      const pr = PRIORITY_RANK[a.priority] - PRIORITY_RANK[b.priority];
      if (pr !== 0) return pr;
      if (a.order !== b.order) return a.order - b.order;
      return a.createdAt.localeCompare(b.createdAt);
    }
    if (a.order !== b.order) return a.order - b.order;
    return a.createdAt.localeCompare(b.createdAt);
  });
  return copy;
}

export function sortUpcomingTasks(tasks: Task[]): Task[] {
  return sortActiveTasks(tasks, "dueTime");
}

export function isFutureDay(iso?: string | null, now = new Date()): boolean {
  if (!iso) return false;
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return false;
  const startOfTomorrow = new Date(
    now.getFullYear(),
    now.getMonth(),
    now.getDate() + 1,
  ).getTime();
  return d.getTime() >= startOfTomorrow;
}

export function sortCompletedTasks(tasks: Task[]): Task[] {
  return [...tasks].sort((a, b) => {
    const ca = a.completedAt ?? a.updatedAt;
    const cb = b.completedAt ?? b.updatedAt;
    return cb.localeCompare(ca);
  });
}

export function formatDueShort(
  iso?: string | null,
  locale: "zh" | "en" = "zh",
): { label: string; overdue: boolean } | null {
  if (!iso) return null;
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return null;

  const now = new Date();
  const overdue = d.getTime() < now.getTime();
  const hh = String(d.getHours()).padStart(2, "0");
  const mm = String(d.getMinutes()).padStart(2, "0");

  const startOfToday = new Date(now.getFullYear(), now.getMonth(), now.getDate()).getTime();
  const startOfDue = new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime();
  const dayDiff = Math.round((startOfDue - startOfToday) / 86_400_000);

  if (dayDiff === 0) return { label: `${locale === "en" ? "Today" : "今天"} ${hh}:${mm}`, overdue };
  if (dayDiff === 1)
    return { label: `${locale === "en" ? "Tomorrow" : "明天"} ${hh}:${mm}`, overdue };
  if (dayDiff === -1)
    return { label: `${locale === "en" ? "Yesterday" : "昨天"} ${hh}:${mm}`, overdue };

  const mo = String(d.getMonth() + 1).padStart(2, "0");
  const da = String(d.getDate()).padStart(2, "0");
  return { label: `${mo}-${da} ${hh}:${mm}`, overdue };
}

export function formatTimeShort(iso?: string | null): string {
  if (!iso) return "";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "";
  const hh = String(d.getHours()).padStart(2, "0");
  const mm = String(d.getMinutes()).padStart(2, "0");
  return `${hh}:${mm}`;
}

export function toLocalDateTimeInput(iso?: string | null): string {
  if (!iso) return "";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "";
  const yyyy = d.getFullYear();
  const mo = String(d.getMonth() + 1).padStart(2, "0");
  const da = String(d.getDate()).padStart(2, "0");
  const hh = String(d.getHours()).padStart(2, "0");
  const mm = String(d.getMinutes()).padStart(2, "0");
  return `${yyyy}-${mo}-${da}T${hh}:${mm}`;
}

export function fromLocalDateTimeInput(val: string): string | null {
  if (!val) return null;
  const d = new Date(val);
  if (Number.isNaN(d.getTime())) return null;
  return d.toISOString();
}
