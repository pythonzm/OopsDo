import { useEffect, useMemo, useRef, useState } from "react";
import { AlertTriangle, RotateCcw, X } from "lucide-react";
import { onWailsEvent } from "./lib/wailsBridge";
import { sortActiveTasks, sortCompletedTasks } from "./lib/sortTasks";
import { useAppStore } from "./store/useAppStore";
import type { Settings, Task, WorkspaceData } from "./types";
import { HeaderBar } from "./components/HeaderBar";
import { ListStrip } from "./components/ListStrip";
import { QuickAddBar } from "./components/QuickAddBar";
import { TaskList } from "./components/TaskList";
import { SettingsSheet } from "./components/SettingsSheet";
import { SearchBar } from "./components/SearchBar";
import { OverdueBar } from "./components/OverdueBar";
import { EdgeCapsule } from "./components/EdgeCapsule";

function matchesSearch(t: Task, q: string): boolean {
  if (t.title.toLowerCase().includes(q) || t.notes.toLowerCase().includes(q)) {
    return true;
  }
  if (t.subtasks.some((s) => s.title.toLowerCase().includes(q))) {
    return true;
  }
  if ((t.links ?? []).some((l) => l.label.toLowerCase().includes(q) || l.target.toLowerCase().includes(q))) {
    return true;
  }
  return false;
}

export function App() {
  const init = useAppStore((s) => s.init);
  const workspace = useAppStore((s) => s.workspace);
  const settings = useAppStore((s) => s.settings);
  const systemDark = useAppStore((s) => s.systemDark);
  const warning = useAppStore((s) => s.warning);
  const toastBanner = useAppStore((s) => s.toastBanner);
  const toastCanUndo = useAppStore((s) => s.toastCanUndo);
  const settingsOpen = useAppStore((s) => s.settingsOpen);
  const searchOpen = useAppStore((s) => s.searchOpen);
  const searchQuery = useAppStore((s) => s.searchQuery);
  const searchAllLists = useAppStore((s) => s.searchAllLists);
  const edgePreviewOpen = useAppStore((s) => s.edgePreviewOpen);

  const setWorkspace = useAppStore((s) => s.setWorkspace);
  const setSettings = useAppStore((s) => s.setSettings);
  const setSystemDark = useAppStore((s) => s.setSystemDark);
  const setExpandedTaskId = useAppStore((s) => s.setExpandedTaskId);
  const setSettingsOpen = useAppStore((s) => s.setSettingsOpen);
  const setSearchOpen = useAppStore((s) => s.setSearchOpen);
  const setEdgePreview = useAppStore((s) => s.setEdgePreview);
  const triggerQuickAddFocus = useAppStore((s) => s.triggerQuickAddFocus);
  const dismissWarning = useAppStore((s) => s.dismissWarning);
  const undo = useAppStore((s) => s.undo);
  const handleFilesDropped = useAppStore((s) => s.handleFilesDropped);

  const [hovered, setHovered] = useState(false);
  const [focused, setFocused] = useState(false);
  const leaveTimerRef = useRef<number | null>(null);

  useEffect(() => {
    void init();
    const unsubs = [
      onWailsEvent<WorkspaceData>("workspace:updated", (ws) => setWorkspace(ws)),
      onWailsEvent<Settings>("settings:updated", (cfg) => setSettings(cfg)),
      onWailsEvent<boolean>("theme:system-changed", (dark) => setSystemDark(dark)),
      onWailsEvent("ui:focus-quick-add", () => triggerQuickAddFocus()),
      onWailsEvent("ui:open-settings", () => setSettingsOpen(true)),
      onWailsEvent<string[]>("ui:files-dropped", (paths) => {
        if (Array.isArray(paths) && paths.length > 0) {
          void handleFilesDropped(paths);
        }
      }),
      onWailsEvent<string>("ui:highlight-task", (taskId) => {
        if (taskId) {
          setSettingsOpen(false);
          setExpandedTaskId(taskId);
        }
      }),
    ];
    return () => {
      unsubs.forEach((fn) => fn());
    };
  }, [
    handleFilesDropped,
    init,
    setExpandedTaskId,
    setSettings,
    setSettingsOpen,
    setSystemDark,
    setWorkspace,
    triggerQuickAddFocus,
  ]);

  // Track window focus & keyboard shortcuts (Ctrl+Z undo, Ctrl+F search, Escape close).
  useEffect(() => {
    const onFocus = () => setFocused(true);
    const onBlur = () => setFocused(false);
    const onKeyDown = (e: KeyboardEvent) => {
      const target = e.target as HTMLElement | null;
      const inEditable =
        target instanceof HTMLInputElement ||
        target instanceof HTMLTextAreaElement ||
        target?.isContentEditable;

      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "f") {
        e.preventDefault();
        setSettingsOpen(false);
        setSearchOpen(true);
        return;
      }
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "z" && !e.shiftKey && !inEditable) {
        e.preventDefault();
        void undo();
        return;
      }
      if (e.key === "Escape") {
        if (settingsOpen) {
          setSettingsOpen(false);
        } else if (searchOpen) {
          setSearchOpen(false);
        }
      }
    };

    window.addEventListener("focus", onFocus);
    window.addEventListener("blur", onBlur);
    window.addEventListener("keydown", onKeyDown);
    return () => {
      window.removeEventListener("focus", onFocus);
      window.removeEventListener("blur", onBlur);
      window.removeEventListener("keydown", onKeyDown);
    };
  }, [searchOpen, setSearchOpen, setSettingsOpen, settingsOpen, undo]);

  // Apply resolved Dark/Light theme and live CSS background opacity (boosted on hover/focus when enabled).
  useEffect(() => {
    const resolvedDark =
      settings.theme === "dark" || (settings.theme === "system" && systemDark);
    document.documentElement.dataset.theme = resolvedDark ? "dark" : "light";

    const isActiveInteraction = hovered || focused || settingsOpen || edgePreviewOpen;
    const effectiveOpacity =
      settings.focusOpaque && isActiveInteraction
        ? Math.max(settings.opacity, 0.92)
        : settings.opacity;
    document.documentElement.style.setProperty("--surface-alpha", String(effectiveOpacity));
  }, [settings.theme, settings.opacity, settings.focusOpaque, systemDark, hovered, focused, settingsOpen, edgePreviewOpen]);

  const activeList = useMemo(() => {
    return (
      workspace.lists.find((l) => l.id === workspace.activeListId) ??
      workspace.lists[0]
    );
  }, [workspace.lists, workspace.activeListId]);

  const listNamesById = useMemo(() => {
    const map: Record<string, string> = {};
    for (const l of workspace.lists) {
      map[l.id] = l.name;
    }
    return map;
  }, [workspace.lists]);

  const trimmedQuery = searchQuery.trim().toLowerCase();
  const isFiltered = searchOpen && trimmedQuery.length > 0;

  const { activeTasks, completedTasks, overdueCount } = useMemo(() => {
    if (!activeList) return { activeTasks: [], completedTasks: [], overdueCount: 0 };

    const scoped =
      isFiltered && searchAllLists
        ? workspace.tasks
        : workspace.tasks.filter((t) => t.listId === activeList.id);

    const nowMs = Date.now();
    const overdue = workspace.tasks.filter(
      (t) =>
        t.listId === activeList.id &&
        !t.completed &&
        t.dueAt &&
        new Date(t.dueAt).getTime() < nowMs,
    ).length;

    const filtered = isFiltered ? scoped.filter((t) => matchesSearch(t, trimmedQuery)) : scoped;

    const active = sortActiveTasks(
      filtered.filter((t) => !t.completed),
      activeList.sortMode,
    );
    const completed = sortCompletedTasks(filtered.filter((t) => t.completed));
    return { activeTasks: active, completedTasks: completed, overdueCount: overdue };
  }, [activeList, isFiltered, searchAllLists, trimmedQuery, workspace.tasks]);

  // Edge Capsule collapsed presentation (docked flush to left/right edge).
  if (settings.collapsed && settings.collapseStyle === "capsule" && !edgePreviewOpen) {
    return <EdgeCapsule activeCount={activeTasks.length} overdueCount={overdueCount} />;
  }

  const handleMouseEnter = () => {
    if (leaveTimerRef.current) {
      window.clearTimeout(leaveTimerRef.current);
      leaveTimerRef.current = null;
    }
    setHovered(true);
  };

  const handleMouseLeave = () => {
    setHovered(false);
    if (settings.collapsed && settings.collapseStyle === "capsule" && edgePreviewOpen) {
      leaveTimerRef.current = window.setTimeout(() => {
        const activeEl = document.activeElement;
        const typing =
          activeEl instanceof HTMLInputElement || activeEl instanceof HTMLTextAreaElement;
        if (!typing) {
          void setEdgePreview(false);
        }
      }, 280);
    }
  };

  const showBody = !settings.collapsed || edgePreviewOpen;

  return (
    <div
      onMouseEnter={handleMouseEnter}
      onMouseLeave={handleMouseLeave}
      className="widget-shell relative flex h-screen w-screen flex-col overflow-hidden rounded-xl"
    >
      <HeaderBar
        activeListName={activeList?.name ?? "待办"}
        activeCount={activeTasks.length}
      />

      {showBody && (
        <>
          {warning && (
            <div className="mx-2.5 mt-1 flex items-start gap-1.5 rounded-lg border border-amber-400/35 bg-amber-500/15 px-2.5 py-1.5 text-[11px] leading-snug text-amber-200">
              <AlertTriangle className="mt-0.5 h-3.5 w-3.5 shrink-0 text-amber-400" />
              <span className="flex-1">{warning}</span>
              <button
                type="button"
                onClick={() => void dismissWarning()}
                className="rounded p-0.5 hover:bg-white/10"
                title="关闭提示"
              >
                <X className="h-3 w-3" />
              </button>
            </div>
          )}

          {activeList && <ListStrip activeList={activeList} />}

          {searchOpen && <SearchBar />}

          {activeList && !isFiltered && (
            <OverdueBar listId={activeList.id} count={overdueCount} />
          )}

          {activeList && <QuickAddBar listId={activeList.id} />}

          {activeList && (
            <TaskList
              list={activeList}
              activeTasks={activeTasks}
              completedTasks={completedTasks}
              isFiltered={isFiltered}
              listNamesById={isFiltered && searchAllLists ? listNamesById : undefined}
            />
          )}

          {toastBanner && (
            <div className="pointer-events-none absolute right-3 bottom-3 left-3 z-30 flex justify-center">
              <div className="pointer-events-auto flex items-center gap-2 rounded-lg border border-sky-400/30 bg-slate-900/92 px-3 py-1.5 text-xs text-slate-100 shadow-lg backdrop-blur">
                <span>{toastBanner}</span>
                {toastCanUndo && (
                  <button
                    type="button"
                    onClick={() => void undo()}
                    className="inline-flex items-center gap-1 rounded bg-sky-500/25 px-1.5 py-0.5 text-[11px] font-medium text-sky-300 hover:bg-sky-500/40"
                  >
                    <RotateCcw className="h-3 w-3" />
                    <span>撤销</span>
                  </button>
                )}
              </div>
            </div>
          )}

          {settingsOpen && <SettingsSheet />}
        </>
      )}
    </div>
  );
}
