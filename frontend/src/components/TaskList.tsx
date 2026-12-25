import { useMemo, useState } from "react";
import {
  DndContext,
  PointerSensor,
  closestCenter,
  useSensor,
  useSensors,
  type DragEndEvent,
} from "@dnd-kit/core";
import {
  SortableContext,
  arrayMove,
  verticalListSortingStrategy,
} from "@dnd-kit/sortable";
import { CalendarClock, CheckCircle2, ChevronDown, ChevronRight, SearchX } from "lucide-react";
import { useT } from "../lib/i18n";
import { isFutureDay, sortUpcomingTasks } from "../lib/sortTasks";
import { useAppStore } from "../store/useAppStore";
import type { Task, TaskList as TaskListModel } from "../types";
import { TaskRow } from "./TaskRow";
import { CompletedDrawer } from "./CompletedDrawer";

const UPCOMING_OPEN_KEY = "oopsdo:upcomingOpen:v1";

function loadUpcomingOpen(): boolean {
  try {
    const v = localStorage.getItem(UPCOMING_OPEN_KEY);
    return v === null ? true : v === "1";
  } catch {
    return true;
  }
}

interface TaskListProps {
  list: TaskListModel;
  activeTasks: Task[];
  completedTasks: Task[];
  isFiltered: boolean;
  dayKey: string;
  listNamesById?: Record<string, string>;
}

export function TaskList({
  list,
  activeTasks,
  completedTasks,
  isFiltered,
  dayKey,
  listNamesById,
}: TaskListProps) {
  const { t } = useT();
  const reorderTasks = useAppStore((s) => s.reorderTasks);
  const expandedTaskId = useAppStore((s) => s.expandedTaskId);
  const [upcomingOpen, setUpcomingOpen] = useState(loadUpcomingOpen);
  const canDrag = list.sortMode === "manual" && !isFiltered;

  const { currentTasks, upcomingTasks } = useMemo(() => {
    if (isFiltered) {
      return { currentTasks: activeTasks, upcomingTasks: [] as Task[] };
    }
    const now = new Date();
    const cur: Task[] = [];
    const up: Task[] = [];
    for (const task of activeTasks) {
      if (isFutureDay(task.dueAt, now)) {
        up.push(task);
      } else {
        cur.push(task);
      }
    }
    return { currentTasks: cur, upcomingTasks: sortUpcomingTasks(up) };
  }, [activeTasks, dayKey, isFiltered]);

  const toggleUpcoming = () => {
    setUpcomingOpen((prev) => {
      const next = !prev;
      try {
        localStorage.setItem(UPCOMING_OPEN_KEY, next ? "1" : "0");
      } catch {
        // ignore storage errors
      }
      return next;
    });
  };

  const sensors = useSensors(
    useSensor(PointerSensor, {
      activationConstraint: { distance: 5 },
    }),
  );

  const handleDragEnd = (event: DragEndEvent) => {
    if (!canDrag) return;
    const { active, over } = event;
    if (!over || active.id === over.id) return;

    const oldIndex = currentTasks.findIndex((t) => t.id === active.id);
    const newIndex = currentTasks.findIndex((t) => t.id === over.id);
    if (oldIndex < 0 || newIndex < 0) return;

    const reordered = arrayMove(currentTasks, oldIndex, newIndex);
    void reorderTasks(list.id, [
      ...reordered.map((t) => t.id),
      ...upcomingTasks.map((t) => t.id),
    ]);
  };

  return (
    <div className="thin-scroll flex min-h-0 flex-1 flex-col overflow-y-auto px-2 py-2">
      {currentTasks.length === 0 ? (
        <div
          className={`flex flex-col items-center justify-center gap-2 text-center text-[var(--text-muted)] ${
            upcomingTasks.length > 0 ? "py-5" : "flex-1 py-10"
          }`}
        >
          {isFiltered ? (
            <>
              <SearchX className="h-8 w-8 opacity-40" />
              <p className="text-xs">{t("search.noResults")}</p>
            </>
          ) : upcomingTasks.length > 0 ? (
            <>
              <CheckCircle2 className="h-6 w-6 text-[var(--success)] opacity-70" />
              <p className="text-xs">{t("task.todayClear")}</p>
            </>
          ) : (
            <>
              <CheckCircle2 className="h-8 w-8 opacity-40" />
              <p className="text-xs">{t("task.empty")}</p>
            </>
          )}
        </div>
      ) : canDrag ? (
        <DndContext
          sensors={sensors}
          collisionDetection={closestCenter}
          onDragEnd={handleDragEnd}
        >
          <SortableContext
            items={currentTasks.map((t) => t.id)}
            strategy={verticalListSortingStrategy}
          >
            <div className="flex flex-col gap-1">
              {currentTasks.map((task) => (
                <TaskRow
                  key={task.id}
                  task={task}
                  draggable
                  listBadge={listNamesById?.[task.listId]}
                />
              ))}
            </div>
          </SortableContext>
        </DndContext>
      ) : (
        <div className="flex flex-col gap-1">
          {currentTasks.map((task) => (
            <TaskRow
              key={task.id}
              task={task}
              draggable={false}
              listBadge={listNamesById?.[task.listId]}
            />
          ))}
        </div>
      )}

      {upcomingTasks.length > 0 && (
        <div className="mt-3 border-t border-[var(--border-subtle)] pt-2">
          <div className="flex items-center justify-between px-1">
            <button
              type="button"
              onClick={toggleUpcoming}
              className="flex items-center gap-1 text-[11px] font-medium text-[var(--text-secondary)] hover:text-[var(--text-primary)]"
            >
              {upcomingOpen ? (
                <ChevronDown className="h-3.5 w-3.5" />
              ) : (
                <ChevronRight className="h-3.5 w-3.5" />
              )}
              <CalendarClock className="h-3 w-3 opacity-75" />
              <span>{t("upcoming.header", { count: upcomingTasks.length })}</span>
            </button>
          </div>

          {upcomingOpen && (
            <div className="mt-1.5 flex flex-col gap-1">
              {upcomingTasks.map((task) => (
                <div
                  key={task.id}
                  className={`transition-opacity ${
                    expandedTaskId === task.id
                      ? "opacity-100"
                      : "opacity-80 hover:opacity-100 focus-within:opacity-100"
                  }`}
                >
                  <TaskRow
                    task={task}
                    draggable={false}
                    listBadge={listNamesById?.[task.listId]}
                  />
                </div>
              ))}
            </div>
          )}
        </div>
      )}

      <CompletedDrawer listId={list.id} tasks={completedTasks} />
    </div>
  );
}
