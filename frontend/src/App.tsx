import { useEffect, useMemo, useState } from "react";
import { AlertTriangle, ArrowDownToLine, RotateCcw, X } from "lucide-react";
import { useT } from "./lib/i18n";
import { onWailsEvent } from "./lib/wailsBridge";
import { sortActiveTasks, sortCompletedTasks } from "./lib/sortTasks";
import { useAppStore } from "./store/useAppStore";
import type { Settings, SyncState, Task, UpdateInfo, WorkspaceData } from "./types";
import { HeaderBar } from "./components/HeaderBar";
import { ListStrip } from "./components/ListStrip";
import { QuickAddBar } from "./components/QuickAddBar";
import { TaskList } from "./components/TaskList";
import { SettingsSheet } from "./components/SettingsSheet";
import { SearchBar } from "./components/SearchBar";
import { OverdueBar } from "./components/OverdueBar";
import { EdgeCapsule } from "./components/EdgeCapsule";
import { FocusBar } from "./components/FocusBar";

function matchesSearch(t: Task, q: string): boolean {
  if (t.title.toLowerCase().includes(q) || t.notes.toLowerCase().includes(q)) {
    return true;
  }
  if (t.subtasks.some((s) => s.title.toLowerCase().includes(q))) {
    return true;
  }
  if (
    (t.links ?? []).some(
      (l) => l.label.toLowerCase().includes(q) || l.target.toLowerCase().includes(q),
    )
  ) {
    return true;
  }
  return false;
}

export function App() {
  const { t } = useT();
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
  const expandedTaskId = useAppStore((s) => s.expandedTaskId);
  const edgeHidden = useAppStore((s) => s.edgeHidden);
  const focus = useAppStore((s) => s.focus);
  const updateInfo = useAppStore((s) => s.updateInfo);
  const updateDismissed = useAppStore((s) => s.updateDismissed);

  const setWorkspace = useAppStore((s) => s.setWorkspace);
  const setSettings = useAppStore((s) => s.setSettings);
  const setEdgeHidden = useAppStore((s) => s.setEdgeHidden);
  const setEdgeHold = useAppStore((s) => s.setEdgeHold);
  const setSystemDark = useAppStore((s) => s.setSystemDark);
  const setSyncState = useAppStore((s) => s.setSyncState);
  const setUpdateInfo = useAppStore((s) => s.setUpdateInfo);
  const dismissUpdateBanner = useAppStore((s) => s.dismissUpdateBanner);
  const openLink = useAppStore((s) => s.openLink);
  const setExpandedTaskId = useAppStore((s) => s.setExpandedTaskId);
  const setSettingsOpen = useAppStore((s) => s.setSettingsOpen);
  const setSearchOpen = useAppStore((s) => s.setSearchOpen);
  const triggerQuickAddFocus = useAppStore((s) => s.triggerQuickAddFocus);
  const dismissWarning = useAppStore((s) => s.dismissWarning);
  const undo = useAppStore((s) => s.undo);
  const handleFilesDropped = useAppStore((s) => s.handleFilesDropped);
  const completeFocusTick = useAppStore((s) => s.completeFocusTick);

  const [hovered, setHovered] = useState(false);
  const [focused, setFocused] = useState(false);
  const [typingInField, setTypingInField] = useState(false);
  const [focusNowMs, setFocusNowMs] = useState(() => Date.now());
  const [dayKey, setDayKey] = useState(() => {
    const d = new Date();
    return `${d.getFullYear()}-${d.getMonth()}-${d.getDate()}`;
  });

  useEffect(() => {
    void init();
    const unsubs = [
      onWailsEvent<WorkspaceData>("workspace:updated", (ws) => setWorkspace(ws)),
      onWailsEvent<Settings>("settings:updated", (cfg) => setSettings(cfg)),
      onWailsEvent<boolean>("ui:edge-hidden-changed", (hidden) => setEdgeHidden(Boolean(hidden))),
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
      onWailsEvent<SyncState>("sync:status-updated", (ss) => setSyncState(ss)),
      onWailsEvent<UpdateInfo>("app:update-available", (info) => setUpdateInfo(info)),
    ];
    return () => {
      unsubs.forEach((fn) => fn());
    };
  }, [
    handleFilesDropped,
    init,
    setEdgeHidden,
    setExpandedTaskId,
    setSettings,
    setSettingsOpen,
    setSyncState,
    setSystemDark,
    setUpdateInfo,
    setWorkspace,
    triggerQuickAddFocus,
  ]);

  // Refresh local-day grouping (Today vs Upcoming) and overdue counts across midnight.
  useEffect(() => {
    const id = window.setInterval(() => {
      const d = new Date();
      const nextKey = `${d.getFullYear()}-${d.getMonth()}-${d.getDate()}`;
      setDayKey((prev) => (prev === nextKey ? prev : nextKey));
    }, 60_000);
    return () => window.clearInterval(id);
  }, []);

  // Focus timer ticker (keeps both FocusBar and EdgeCapsule in sync without drift).
  useEffect(() => {
    if (!focus.active || !focus.running) return;
    setFocusNowMs(Date.now());
    const id = window.setInterval(() => {
      setFocusNowMs(Date.now());
      completeFocusTick();
    }, 500);
    return () => window.clearInterval(id);
  }, [focus.active, focus.running, focus.endAtMs, completeFocusTick]);

  // Track focus, editable field typing (for edge auto-hide hold), and keyboard shortcuts.
  useEffect(() => {
    const isEditable = (el: Element | null) =>
      el instanceof HTMLInputElement ||
      el instanceof HTMLTextAreaElement ||
      el instanceof HTMLSelectElement ||
      (el instanceof HTMLElement && el.isContentEditable);

    const syncTyping = () => setTypingInField(isEditable(document.activeElement));
    const onFocus = () => {
      setFocused(true);
      syncTyping();
    };
    const onBlur = () => {
      setFocused(false);
      setTypingInField(false);
    };
    const onKeyDown = (e: KeyboardEvent) => {
      const target = e.target as Element | null;
      const inEditable = isEditable(target);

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
    document.addEventListener("focusin", syncTyping);
    document.addEventListener("focusout", syncTyping);
    window.addEventListener("keydown", onKeyDown);
    return () => {
      window.removeEventListener("focus", onFocus);
      window.removeEventListener("blur", onBlur);
      document.removeEventListener("focusin", syncTyping);
      document.removeEventListener("focusout", syncTyping);
      window.removeEventListener("keydown", onKeyDown);
    };
  }, [searchOpen, setSearchOpen, setSettingsOpen, settingsOpen, undo]);

  // Pause Win32 edge auto-hide while user is actively typing, editing task details, searching, or in Settings.
  useEffect(() => {
    const hold = typingInField || settingsOpen || searchOpen || expandedTaskId !== null;
    void setEdgeHold(hold);
  }, [typingInField, settingsOpen, searchOpen, expandedTaskId, setEdgeHold]);

  // Apply resolved Dark/Light theme and live CSS background opacity (boosted on hover/focus when enabled).
  useEffect(() => {
    const resolvedDark =
      settings.theme === "dark" || (settings.theme === "system" && systemDark);
    document.documentElement.dataset.theme = resolvedDark ? "dark" : "light";

    const isActiveInteraction = hovered || focused || (settings.edgeDocked && !edgeHidden);
    const effectiveOpacity = settingsOpen
      ? 1
      : settings.focusOpaque && isActiveInteraction
        ? Math.max(settings.opacity, 0.92)
        : settings.opacity;
    document.documentElement.style.setProperty("--surface-alpha", String(effectiveOpacity));
  }, [
    settings.theme,
    settings.opacity,
    settings.focusOpaque,
    settings.edgeDocked,
    systemDark,
    hovered,
    focused,
    settingsOpen,
    edgeHidden,
  ]);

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

  const { activeTasks, completedTasks, overdueCount, needsInputCount, workingCount } =
    useMemo(() => {
      if (!activeList) {
        return {
          activeTasks: [],
          completedTasks: [],
          overdueCount: 0,
          needsInputCount: 0,
          workingCount: 0,
        };
      }

      const scoped =
        isFiltered && searchAllLists
          ? workspace.tasks
          : workspace.tasks.filter((t) => t.listId === activeList.id);

      const nowMs = Date.now();
      let overdue = 0;
      let needsInput = 0;
      let working = 0;
      for (const task of workspace.tasks) {
        if (task.completed) continue;
        if (task.agentState === "needs_input") needsInput++;
        if (task.agentState === "working") working++;
        if (task.listId === activeList.id && task.dueAt && new Date(task.dueAt).getTime() < nowMs) {
          overdue++;
        }
      }

      const filtered = isFiltered ? scoped.filter((t) => matchesSearch(t, trimmedQuery)) : scoped;

      const active = sortActiveTasks(
        filtered.filter((t) => !t.completed),
        activeList.sortMode,
      );
      const completed = sortCompletedTasks(filtered.filter((t) => t.completed));
      return {
        activeTasks: active,
        completedTasks: completed,
        overdueCount: overdue,
        needsInputCount: needsInput,
        workingCount: working,
      };
    }, [activeList, dayKey, isFiltered, searchAllLists, trimmedQuery, workspace.tasks]);

  // Render compact Edge Capsule whenever Win32 edge-hide has retracted the window.
  if (edgeHidden) {
    return (
      <EdgeCapsule
        activeCount={activeTasks.length}
        overdueCount={overdueCount}
        needsInputCount={needsInputCount}
        workingCount={workingCount}
        nowMs={focusNowMs}
      />
    );
  }

  const showBody = !settings.collapsed || settings.collapseStyle === "capsule";

  return (
    <div
      onMouseEnter={() => setHovered(true)}
      onMouseLeave={() => setHovered(false)}
      className="widget-shell relative flex h-screen w-screen flex-col overflow-hidden rounded-xl"
    >
      <HeaderBar
        activeListName={activeList?.name ?? t("common.defaultList")}
        activeCount={activeTasks.length}
        nowMs={focusNowMs}
      />

      {showBody && (
        <>
          {settingsOpen ? (
            <SettingsSheet />
          ) : (
            <>
              {updateInfo?.hasUpdate && !updateDismissed && (
                <div className="mx-2.5 mt-1 flex items-center justify-between gap-2 rounded-lg border border-sky-400/35 bg-sky-500/15 px-2.5 py-1.5 text-[11px] text-sky-200">
                  <div className="flex min-w-0 items-center gap-1.5">
                    <ArrowDownToLine className="h-3.5 w-3.5 shrink-0 text-sky-400" />
                    <span className="truncate font-medium">
                      {t("update.availableBanner", { ver: updateInfo.latestVersion })}
                    </span>
                  </div>
                  <div className="flex shrink-0 items-center gap-1">
                    {(updateInfo.downloadUrl || updateInfo.releaseUrl) && (
                      <button
                        type="button"
                        onClick={() =>
                          void openLink(updateInfo.downloadUrl || updateInfo.releaseUrl || "")
                        }
                        className="rounded bg-sky-500/30 px-1.5 py-0.5 text-[10px] font-medium text-sky-100 hover:bg-sky-500/45"
                      >
                        {t("update.download")}
                      </button>
                    )}
                    <button
                      type="button"
                      onClick={dismissUpdateBanner}
                      className="rounded p-0.5 hover:bg-white/10"
                      title={t("common.close")}
                    >
                      <X className="h-3 w-3" />
                    </button>
                  </div>
                </div>
              )}

              {warning && (
                <div className="mx-2.5 mt-1 flex items-start gap-1.5 rounded-lg border border-amber-400/35 bg-amber-500/15 px-2.5 py-1.5 text-[11px] leading-snug text-amber-200">
                  <AlertTriangle className="mt-0.5 h-3.5 w-3.5 shrink-0 text-amber-400" />
                  <span className="flex-1">{warning}</span>
                  <button
                    type="button"
                    onClick={() => void dismissWarning()}
                    className="rounded p-0.5 hover:bg-white/10"
                    title={t("banner.dismissWarning")}
                  >
                    <X className="h-3 w-3" />
                  </button>
                </div>
              )}

              <FocusBar nowMs={focusNowMs} />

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
                  dayKey={dayKey}
                  listNamesById={isFiltered && searchAllLists ? listNamesById : undefined}
                />
              )}
            </>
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
                    <span>{t("common.undo")}</span>
                  </button>
                )}
              </div>
            </div>
          )}
        </>
      )}
    </div>
  );
}
