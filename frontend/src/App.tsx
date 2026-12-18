import { useEffect, useMemo } from "react";
import { AlertTriangle, X } from "lucide-react";
import { onWailsEvent } from "./lib/wailsBridge";
import { sortActiveTasks, sortCompletedTasks } from "./lib/sortTasks";
import { useAppStore } from "./store/useAppStore";
import type { Settings, WorkspaceData } from "./types";
import { HeaderBar } from "./components/HeaderBar";
import { ListStrip } from "./components/ListStrip";
import { QuickAddBar } from "./components/QuickAddBar";
import { TaskList } from "./components/TaskList";
import { SettingsSheet } from "./components/SettingsSheet";

export function App() {
  const init = useAppStore((s) => s.init);
  const workspace = useAppStore((s) => s.workspace);
  const settings = useAppStore((s) => s.settings);
  const systemDark = useAppStore((s) => s.systemDark);
  const warning = useAppStore((s) => s.warning);
  const toastBanner = useAppStore((s) => s.toastBanner);
  const settingsOpen = useAppStore((s) => s.settingsOpen);

  const setWorkspace = useAppStore((s) => s.setWorkspace);
  const setSettings = useAppStore((s) => s.setSettings);
  const setSystemDark = useAppStore((s) => s.setSystemDark);
  const setExpandedTaskId = useAppStore((s) => s.setExpandedTaskId);
  const setSettingsOpen = useAppStore((s) => s.setSettingsOpen);
  const triggerQuickAddFocus = useAppStore((s) => s.triggerQuickAddFocus);
  const dismissWarning = useAppStore((s) => s.dismissWarning);

  useEffect(() => {
    void init();
    const unsubs = [
      onWailsEvent<WorkspaceData>("workspace:updated", (ws) => setWorkspace(ws)),
      onWailsEvent<Settings>("settings:updated", (cfg) => setSettings(cfg)),
      onWailsEvent<boolean>("theme:system-changed", (dark) => setSystemDark(dark)),
      onWailsEvent("ui:focus-quick-add", () => triggerQuickAddFocus()),
      onWailsEvent("ui:open-settings", () => setSettingsOpen(true)),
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
  }, [init, setExpandedTaskId, setSettings, setSettingsOpen, setSystemDark, setWorkspace, triggerQuickAddFocus]);

  // Apply resolved Dark/Light theme and live CSS background opacity without fading text.
  useEffect(() => {
    const resolvedDark =
      settings.theme === "dark" || (settings.theme === "system" && systemDark);
    document.documentElement.dataset.theme = resolvedDark ? "dark" : "light";
    document.documentElement.style.setProperty("--surface-alpha", String(settings.opacity));
  }, [settings.theme, settings.opacity, systemDark]);

  const activeList = useMemo(() => {
    return (
      workspace.lists.find((l) => l.id === workspace.activeListId) ??
      workspace.lists[0]
    );
  }, [workspace.lists, workspace.activeListId]);

  const { activeTasks, completedTasks } = useMemo(() => {
    if (!activeList) return { activeTasks: [], completedTasks: [] };
    const listTasks = workspace.tasks.filter((t) => t.listId === activeList.id);
    const active = sortActiveTasks(
      listTasks.filter((t) => !t.completed),
      activeList.sortMode,
    );
    const completed = sortCompletedTasks(listTasks.filter((t) => t.completed));
    return { activeTasks: active, completedTasks: completed };
  }, [activeList, workspace.tasks]);

  return (
    <div className="widget-shell relative flex h-screen w-screen flex-col overflow-hidden rounded-xl">
      <HeaderBar
        activeListName={activeList?.name ?? "待办"}
        activeCount={activeTasks.length}
      />

      {!settings.collapsed && (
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

          {activeList && <QuickAddBar listId={activeList.id} />}

          {activeList && (
            <TaskList
              list={activeList}
              activeTasks={activeTasks}
              completedTasks={completedTasks}
            />
          )}

          {toastBanner && (
            <div className="pointer-events-none absolute right-3 bottom-3 left-3 z-30 flex justify-center">
              <div className="rounded-lg border border-sky-400/30 bg-slate-900/90 px-3 py-1.5 text-xs text-slate-100 shadow-lg backdrop-blur">
                {toastBanner}
              </div>
            </div>
          )}

          {settingsOpen && <SettingsSheet />}
        </>
      )}
    </div>
  );
}
