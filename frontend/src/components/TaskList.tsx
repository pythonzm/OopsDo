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
import { CheckCircle2, SearchX } from "lucide-react";
import { useT } from "../lib/i18n";
import { useAppStore } from "../store/useAppStore";
import type { Task, TaskList as TaskListModel } from "../types";
import { TaskRow } from "./TaskRow";
import { CompletedDrawer } from "./CompletedDrawer";

interface TaskListProps {
  list: TaskListModel;
  activeTasks: Task[];
  completedTasks: Task[];
  isFiltered: boolean;
  listNamesById?: Record<string, string>;
}

export function TaskList({
  list,
  activeTasks,
  completedTasks,
  isFiltered,
  listNamesById,
}: TaskListProps) {
  const { t } = useT();
  const reorderTasks = useAppStore((s) => s.reorderTasks);
  const canDrag = list.sortMode === "manual" && !isFiltered;

  const sensors = useSensors(
    useSensor(PointerSensor, {
      activationConstraint: { distance: 5 },
    }),
  );

  const handleDragEnd = (event: DragEndEvent) => {
    if (!canDrag) return;
    const { active, over } = event;
    if (!over || active.id === over.id) return;

    const oldIndex = activeTasks.findIndex((t) => t.id === active.id);
    const newIndex = activeTasks.findIndex((t) => t.id === over.id);
    if (oldIndex < 0 || newIndex < 0) return;

    const reordered = arrayMove(activeTasks, oldIndex, newIndex);
    void reorderTasks(
      list.id,
      reordered.map((t) => t.id),
    );
  };

  return (
    <div className="thin-scroll flex min-h-0 flex-1 flex-col overflow-y-auto px-2 py-2">
      {activeTasks.length === 0 ? (
        <div className="flex flex-1 flex-col items-center justify-center gap-2 py-10 text-center text-[var(--text-muted)]">
          {isFiltered ? (
            <>
              <SearchX className="h-8 w-8 opacity-40" />
              <p className="text-xs">{t("search.noResults")}</p>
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
            items={activeTasks.map((t) => t.id)}
            strategy={verticalListSortingStrategy}
          >
            <div className="flex flex-col gap-1">
              {activeTasks.map((task) => (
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
          {activeTasks.map((task) => (
            <TaskRow
              key={task.id}
              task={task}
              draggable={false}
              listBadge={listNamesById?.[task.listId]}
            />
          ))}
        </div>
      )}

      <CompletedDrawer listId={list.id} tasks={completedTasks} />
    </div>
  );
}
