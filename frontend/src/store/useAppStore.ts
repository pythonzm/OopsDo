import { create } from "zustand";
import { getBackend } from "../lib/wailsBridge";
import type {
  BootstrapState,
  CreateTaskInput,
  HotkeyConfig,
  HotkeyResult,
  PinMode,
  Settings,
  SortMode,
  ThemeMode,
  UpdateTaskInput,
  WorkspaceData,
} from "../types";

const DEFAULT_SETTINGS: Settings = {
  schemaVersion: 1,
  bounds: { x: 80, y: 80, width: 360, height: 540 },
  expandedHeight: 540,
  pinMode: "desktop",
  positionLocked: false,
  collapsed: false,
  opacity: 0.78,
  theme: "system",
  hotkeys: { quickAdd: "Ctrl+Alt+N", togglePin: "Ctrl+Alt+P" },
  autoStart: false,
  dataPath: "",
};

const DEFAULT_WORKSPACE: WorkspaceData = {
  schemaVersion: 1,
  activeListId: "default",
  lists: [
    {
      id: "default",
      name: "待办",
      sortMode: "manual",
      order: 0,
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString(),
    },
  ],
  tasks: [],
};

interface AppStore {
  ready: boolean;
  workspace: WorkspaceData;
  settings: Settings;
  resolvedDataPath: string;
  systemDark: boolean;
  warning: string;
  toastBanner: string;
  hotkeyStatus: HotkeyResult;
  expandedTaskId: string | null;
  settingsOpen: boolean;
  quickAddFocusTick: number;

  init(): Promise<void>;
  setWorkspace(ws: WorkspaceData): void;
  setSettings(cfg: Settings): void;
  setSystemDark(dark: boolean): void;
  setExpandedTaskId(id: string | null): void;
  setSettingsOpen(open: boolean): void;
  triggerQuickAddFocus(): void;
  showBanner(msg: string): void;
  dismissWarning(): Promise<void>;

  // Lists
  createList(name: string): Promise<void>;
  renameList(listId: string, name: string): Promise<void>;
  deleteList(listId: string): Promise<void>;
  setActiveList(listId: string): Promise<void>;
  setListSortMode(listId: string, mode: SortMode): Promise<void>;

  // Tasks
  createTask(input: CreateTaskInput): Promise<void>;
  updateTask(taskId: string, input: UpdateTaskInput): Promise<void>;
  setTaskCompleted(taskId: string, completed: boolean): Promise<void>;
  deleteTask(taskId: string): Promise<void>;
  clearCompleted(listId: string): Promise<void>;
  reorderTasks(listId: string, orderedIds: string[]): Promise<void>;
  snoozeTask(taskId: string, minutes: number): Promise<void>;

  // Subtasks
  addSubtask(taskId: string, title: string): Promise<void>;
  toggleSubtask(taskId: string, subtaskId: string, completed: boolean): Promise<void>;
  updateSubtaskTitle(taskId: string, subtaskId: string, title: string): Promise<void>;
  deleteSubtask(taskId: string, subtaskId: string): Promise<void>;

  // Widget & preferences
  togglePinMode(): Promise<void>;
  setPinMode(mode: PinMode): Promise<void>;
  togglePositionLock(): Promise<void>;
  toggleCollapse(): Promise<void>;
  setOpacity(opacity: number): Promise<void>;
  setTheme(theme: ThemeMode): Promise<void>;
  setAutoStart(enabled: boolean): Promise<void>;
  updateHotkeys(cfg: HotkeyConfig): Promise<void>;
  hideToTray(): Promise<void>;
  quitApp(): Promise<void>;
  exportData(): Promise<void>;
  importData(): Promise<void>;
  switchDataPath(newPath: string, loadExisting: boolean): Promise<void>;
  sendTestToast(): Promise<void>;
}

let bannerTimer: number | null = null;

function applyBootstrap(set: (partial: Partial<AppStore>) => void, b: BootstrapState) {
  set({
    ready: true,
    workspace: b.workspace,
    settings: b.settings,
    resolvedDataPath: b.resolvedDataPath,
    systemDark: b.systemDark,
    warning: b.warning ?? "",
    hotkeyStatus: b.hotkeyStatus ?? {},
  });
}

export const useAppStore = create<AppStore>((set, get) => ({
  ready: false,
  workspace: DEFAULT_WORKSPACE,
  settings: DEFAULT_SETTINGS,
  resolvedDataPath: "",
  systemDark: true,
  warning: "",
  toastBanner: "",
  hotkeyStatus: {},
  expandedTaskId: null,
  settingsOpen: false,
  quickAddFocusTick: 0,

  async init() {
    const api = getBackend();
    if (!api) {
      set({ ready: true });
      return;
    }
    const state = await api.Bootstrap();
    applyBootstrap(set, state);
  },

  setWorkspace: (workspace) => set({ workspace }),
  setSettings: (settings) => set({ settings }),
  setSystemDark: (systemDark) => set({ systemDark }),
  setExpandedTaskId: (expandedTaskId) => set({ expandedTaskId }),
  setSettingsOpen: (settingsOpen) => set({ settingsOpen }),
  triggerQuickAddFocus: () => set((s) => ({ quickAddFocusTick: s.quickAddFocusTick + 1, settingsOpen: false })),

  showBanner(msg: string) {
    if (bannerTimer) window.clearTimeout(bannerTimer);
    set({ toastBanner: msg });
    bannerTimer = window.setTimeout(() => set({ toastBanner: "" }), 3200);
  },

  async dismissWarning() {
    set({ warning: "" });
    const api = getBackend();
    if (api) await api.DismissWarning();
  },

  async createList(name) {
    const api = getBackend();
    if (!api) return;
    try {
      const ws = await api.CreateList(name);
      set({ workspace: ws });
    } catch (e) {
      get().showBanner(String(e));
    }
  },

  async renameList(listId, name) {
    const api = getBackend();
    if (!api) return;
    try {
      const ws = await api.RenameList(listId, name);
      set({ workspace: ws });
    } catch (e) {
      get().showBanner(String(e));
    }
  },

  async deleteList(listId) {
    const api = getBackend();
    if (!api) return;
    try {
      const ws = await api.DeleteList(listId);
      set({ workspace: ws });
    } catch (e) {
      get().showBanner(String(e));
    }
  },

  async setActiveList(listId) {
    const api = getBackend();
    set((s) => ({
      workspace: { ...s.workspace, activeListId: listId },
      expandedTaskId: null,
    }));
    if (!api) return;
    try {
      const ws = await api.SetActiveList(listId);
      set({ workspace: ws });
    } catch (e) {
      get().showBanner(String(e));
    }
  },

  async setListSortMode(listId, mode) {
    const api = getBackend();
    if (!api) return;
    try {
      const ws = await api.SetListSortMode(listId, mode);
      set({ workspace: ws });
    } catch (e) {
      get().showBanner(String(e));
    }
  },

  async createTask(input) {
    const api = getBackend();
    if (!api) return;
    try {
      const ws = await api.CreateTask(input);
      set({ workspace: ws });
    } catch (e) {
      get().showBanner(String(e));
    }
  },

  async updateTask(taskId, input) {
    const api = getBackend();
    if (!api) return;
    try {
      const ws = await api.UpdateTask(taskId, input);
      set({ workspace: ws });
    } catch (e) {
      get().showBanner(String(e));
    }
  },

  async setTaskCompleted(taskId, completed) {
    const api = getBackend();
    if (!api) return;
    try {
      const ws = await api.SetTaskCompleted(taskId, completed);
      set((s) => ({
        workspace: ws,
        expandedTaskId: completed && s.expandedTaskId === taskId ? null : s.expandedTaskId,
      }));
    } catch (e) {
      get().showBanner(String(e));
    }
  },

  async deleteTask(taskId) {
    const api = getBackend();
    if (!api) return;
    try {
      const ws = await api.DeleteTask(taskId);
      set((s) => ({
        workspace: ws,
        expandedTaskId: s.expandedTaskId === taskId ? null : s.expandedTaskId,
      }));
    } catch (e) {
      get().showBanner(String(e));
    }
  },

  async clearCompleted(listId) {
    const api = getBackend();
    if (!api) return;
    try {
      const ws = await api.ClearCompleted(listId);
      set({ workspace: ws });
    } catch (e) {
      get().showBanner(String(e));
    }
  },

  async reorderTasks(listId, orderedIds) {
    const api = getBackend();
    // Optimistic reorder in store for zero-jank drop animation
    set((s) => {
      const pos = new Map(orderedIds.map((id, idx) => [id, idx]));
      const tasks = s.workspace.tasks.map((t) =>
        t.listId === listId && !t.completed && pos.has(t.id)
          ? { ...t, order: pos.get(t.id)! }
          : t,
      );
      return { workspace: { ...s.workspace, tasks } };
    });
    if (!api) return;
    try {
      const ws = await api.ReorderTasks(listId, orderedIds);
      set({ workspace: ws });
    } catch (e) {
      get().showBanner(String(e));
    }
  },

  async snoozeTask(taskId, minutes) {
    const api = getBackend();
    if (!api) return;
    try {
      const ws = await api.SnoozeTask(taskId, minutes);
      set({ workspace: ws });
      get().showBanner(`已延后 ${minutes} 分钟提醒`);
    } catch (e) {
      get().showBanner(String(e));
    }
  },

  async addSubtask(taskId, title) {
    const api = getBackend();
    if (!api) return;
    try {
      const ws = await api.AddSubtask(taskId, title);
      set({ workspace: ws });
    } catch (e) {
      get().showBanner(String(e));
    }
  },

  async toggleSubtask(taskId, subtaskId, completed) {
    const api = getBackend();
    if (!api) return;
    try {
      const ws = await api.ToggleSubtask(taskId, subtaskId, completed);
      set({ workspace: ws });
    } catch (e) {
      get().showBanner(String(e));
    }
  },

  async updateSubtaskTitle(taskId, subtaskId, title) {
    const api = getBackend();
    if (!api) return;
    try {
      const ws = await api.UpdateSubtaskTitle(taskId, subtaskId, title);
      set({ workspace: ws });
    } catch (e) {
      get().showBanner(String(e));
    }
  },

  async deleteSubtask(taskId, subtaskId) {
    const api = getBackend();
    if (!api) return;
    try {
      const ws = await api.DeleteSubtask(taskId, subtaskId);
      set({ workspace: ws });
    } catch (e) {
      get().showBanner(String(e));
    }
  },

  async togglePinMode() {
    const api = getBackend();
    if (!api) return;
    const cfg = await api.TogglePinMode();
    set({ settings: cfg });
  },

  async setPinMode(mode) {
    const api = getBackend();
    if (!api) return;
    const cfg = await api.SetPinMode(mode);
    set({ settings: cfg });
  },

  async togglePositionLock() {
    const api = getBackend();
    if (!api) return;
    const cfg = await api.TogglePositionLock();
    set({ settings: cfg });
  },

  async toggleCollapse() {
    const api = getBackend();
    if (!api) return;
    const cfg = await api.ToggleCollapse();
    set({ settings: cfg, settingsOpen: false });
  },

  async setOpacity(opacity) {
    set((s) => ({ settings: { ...s.settings, opacity } }));
    const api = getBackend();
    if (!api) return;
    const cfg = await api.SetOpacity(opacity);
    set({ settings: cfg });
  },

  async setTheme(theme) {
    set((s) => ({ settings: { ...s.settings, theme } }));
    const api = getBackend();
    if (!api) return;
    const cfg = await api.SetTheme(theme);
    set({ settings: cfg });
  },

  async setAutoStart(enabled) {
    const api = getBackend();
    if (!api) return;
    try {
      const cfg = await api.SetAutoStart(enabled);
      set({ settings: cfg });
    } catch (e) {
      get().showBanner(`开机自启设置失败: ${String(e)}`);
    }
  },

  async updateHotkeys(hk) {
    const api = getBackend();
    if (!api) return;
    try {
      const res = await api.UpdateHotkeys(hk);
      set({ settings: res.settings, hotkeyStatus: res.status });
      if (!res.status.quickAddErr && !res.status.togglePinErr) {
        get().showBanner("全局快捷键已生效");
      }
    } catch (e) {
      get().showBanner(String(e));
    }
  },

  async hideToTray() {
    const api = getBackend();
    if (api) await api.HideToTray();
  },

  async quitApp() {
    const api = getBackend();
    if (api) await api.QuitApp();
  },

  async exportData() {
    const api = getBackend();
    if (!api) return;
    try {
      const dest = await api.ExportData();
      if (dest) get().showBanner(`已导出到 ${dest}`);
    } catch (e) {
      get().showBanner(`导出失败: ${String(e)}`);
    }
  },

  async importData() {
    const api = getBackend();
    if (!api) return;
    try {
      const ws = await api.ImportData();
      set({ workspace: ws });
      get().showBanner("数据导入成功");
    } catch (e) {
      get().showBanner(String(e));
    }
  },

  async switchDataPath(newPath, loadExisting) {
    const api = getBackend();
    if (!api) return;
    try {
      const b = await api.SwitchDataPath(newPath, loadExisting);
      applyBootstrap(set, b);
      get().showBanner("数据存储路径已更新");
    } catch (e) {
      get().showBanner(`切换路径失败: ${String(e)}`);
    }
  },

  async sendTestToast() {
    const api = getBackend();
    if (!api) return;
    try {
      await api.SendTestToast();
      get().showBanner("已发送系统测试通知");
    } catch (e) {
      get().showBanner(`发送失败: ${String(e)}`);
    }
  },
}));
