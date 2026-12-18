import { create } from "zustand";
import { getBackend } from "../lib/wailsBridge";
import type {
  AnchorCorner,
  BootstrapState,
  CollapseStyle,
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
  schemaVersion: 2,
  bounds: { x: 80, y: 80, width: 360, height: 540 },
  expandedBounds: { x: 80, y: 80, width: 360, height: 540 },
  expandedHeight: 540,
  pinMode: "desktop",
  positionLocked: false,
  collapsed: false,
  collapseStyle: "bar",
  autoEdgeHide: true,
  edgeDocked: false,
  dockSide: "right",
  opacity: 0.78,
  focusOpaque: true,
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
  toastCanUndo: boolean;
  canUndo: boolean;
  hotkeyStatus: HotkeyResult;
  expandedTaskId: string | null;
  settingsOpen: boolean;
  searchOpen: boolean;
  searchQuery: string;
  searchAllLists: boolean;
  edgeHidden: boolean;
  quickAddFocusTick: number;

  init(): Promise<void>;
  setWorkspace(ws: WorkspaceData): void;
  setSettings(cfg: Settings): void;
  setEdgeHidden(hidden: boolean): void;
  setSystemDark(dark: boolean): void;
  setExpandedTaskId(id: string | null): void;
  setSettingsOpen(open: boolean): void;
  setSearchOpen(open: boolean): void;
  setSearchQuery(query: string): void;
  setSearchAllLists(all: boolean): void;
  triggerQuickAddFocus(): void;
  showBanner(msg: string, withUndo?: boolean): void;
  dismissWarning(): Promise<void>;
  undo(): Promise<void>;

  // Lists
  createList(name: string): Promise<void>;
  renameList(listId: string, name: string): Promise<void>;
  deleteList(listId: string): Promise<void>;
  setActiveList(listId: string): Promise<void>;
  setListSortMode(listId: string, mode: SortMode): Promise<void>;

  // Tasks
  createTask(input: CreateTaskInput): Promise<void>;
  batchCreateTasks(inputs: CreateTaskInput[]): Promise<void>;
  updateTask(taskId: string, input: UpdateTaskInput): Promise<void>;
  setTaskCompleted(taskId: string, completed: boolean): Promise<void>;
  deleteTask(taskId: string): Promise<void>;
  clearCompleted(listId: string): Promise<void>;
  rescheduleOverdue(listId: string, targetDay: "today" | "tomorrow"): Promise<void>;
  reorderTasks(listId: string, orderedIds: string[]): Promise<void>;
  snoozeTask(taskId: string, minutes: number): Promise<void>;

  // Links / File drops
  addTaskLink(taskId: string, label: string, target: string): Promise<void>;
  deleteTaskLink(taskId: string, linkId: string): Promise<void>;
  openLink(target: string): Promise<void>;
  pickAndAttachFile(taskId: string): Promise<void>;
  handleFilesDropped(paths: string[]): Promise<void>;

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
  setCollapseStyle(style: CollapseStyle): Promise<void>;
  setEdgePreview(open: boolean): Promise<void>;
  setAutoEdgeHide(enabled: boolean): Promise<void>;
  setEdgeHold(hold: boolean): Promise<void>;
  undockEdge(): Promise<void>;
  anchorCorner(corner: AnchorCorner): Promise<void>;
  setOpacity(opacity: number): Promise<void>;
  setFocusOpaque(enabled: boolean): Promise<void>;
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
    canUndo: Boolean(b.canUndo),
    edgeHidden: Boolean(b.edgeHidden),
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
  toastCanUndo: false,
  canUndo: false,
  hotkeyStatus: {},
  expandedTaskId: null,
  settingsOpen: false,
  searchOpen: false,
  searchQuery: "",
  searchAllLists: false,
  edgeHidden: false,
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
  setSettings: (settings) => {
    const prevDocked = get().settings.edgeDocked;
    set({ settings });
    if (!prevDocked && settings.edgeDocked) {
      const sideLabel =
        settings.dockSide === "left"
          ? "左侧"
          : settings.dockSide === "top"
            ? "顶部"
            : "右侧";
      get().showBanner(`已贴靠屏幕${sideLabel}，移开鼠标自动隐藏`);
    }
  },
  setEdgeHidden: (edgeHidden) => set({ edgeHidden }),
  setSystemDark: (systemDark) => set({ systemDark }),
  setExpandedTaskId: (expandedTaskId) => set({ expandedTaskId }),
  setSettingsOpen: (settingsOpen) => set({ settingsOpen }),
  setSearchOpen: (searchOpen) =>
    set((s) => ({
      searchOpen,
      searchQuery: searchOpen ? s.searchQuery : "",
    })),
  setSearchQuery: (searchQuery) => set({ searchQuery }),
  setSearchAllLists: (searchAllLists) => set({ searchAllLists }),
  triggerQuickAddFocus: () =>
    set((s) => ({
      quickAddFocusTick: s.quickAddFocusTick + 1,
      settingsOpen: false,
    })),

  showBanner(msg: string, withUndo = false) {
    if (bannerTimer) window.clearTimeout(bannerTimer);
    set({ toastBanner: msg, toastCanUndo: withUndo });
    bannerTimer = window.setTimeout(
      () => set({ toastBanner: "", toastCanUndo: false }),
      withUndo ? 5000 : 3200,
    );
  },

  async dismissWarning() {
    set({ warning: "" });
    const api = getBackend();
    if (api) await api.DismissWarning();
  },

  async undo() {
    const api = getBackend();
    if (!api) return;
    try {
      const res = await api.Undo();
      set({
        workspace: res.workspace,
        canUndo: res.canUndo,
        toastBanner: "",
        toastCanUndo: false,
      });
      get().showBanner(`已撤销：${res.undoneLabel}`);
    } catch {
      // Nothing to undo
    }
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
      set({ workspace: ws, canUndo: true });
      get().showBanner("已删除列表", true);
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

  async batchCreateTasks(inputs) {
    const api = getBackend();
    if (!api || inputs.length === 0) return;
    try {
      const ws = await api.BatchCreateTasks(inputs);
      set({ workspace: ws, canUndo: true });
      get().showBanner(`已批量添加 ${inputs.length} 条待办`, true);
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
        canUndo: true,
        expandedTaskId: completed && s.expandedTaskId === taskId ? null : s.expandedTaskId,
      }));
      if (completed) {
        get().showBanner("已完成 1 条待办", true);
      }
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
        canUndo: true,
        expandedTaskId: s.expandedTaskId === taskId ? null : s.expandedTaskId,
      }));
      get().showBanner("已删除任务", true);
    } catch (e) {
      get().showBanner(String(e));
    }
  },

  async clearCompleted(listId) {
    const api = getBackend();
    if (!api) return;
    try {
      const ws = await api.ClearCompleted(listId);
      set({ workspace: ws, canUndo: true });
      get().showBanner("已清空已完成任务", true);
    } catch (e) {
      get().showBanner(String(e));
    }
  },

  async rescheduleOverdue(listId, targetDay) {
    const api = getBackend();
    if (!api) return;
    try {
      const res = await api.RescheduleOverdue(listId, targetDay);
      set({ workspace: res.workspace, canUndo: res.count > 0 || get().canUndo });
      if (res.count > 0) {
        get().showBanner(
          `已将 ${res.count} 条过期任务顺延到${targetDay === "tomorrow" ? "明天" : "今天"}`,
          true,
        );
      }
    } catch (e) {
      get().showBanner(String(e));
    }
  },

  async reorderTasks(listId, orderedIds) {
    const api = getBackend();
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

  async addTaskLink(taskId, label, target) {
    const api = getBackend();
    if (!api) return;
    try {
      const ws = await api.AddTaskLink(taskId, label, target);
      set({ workspace: ws });
    } catch (e) {
      get().showBanner(String(e));
    }
  },

  async deleteTaskLink(taskId, linkId) {
    const api = getBackend();
    if (!api) return;
    try {
      const ws = await api.DeleteTaskLink(taskId, linkId);
      set({ workspace: ws, canUndo: true });
      get().showBanner("已移除关联链接", true);
    } catch (e) {
      get().showBanner(String(e));
    }
  },

  async openLink(target) {
    const api = getBackend();
    if (!api) return;
    try {
      await api.OpenLink(target);
    } catch (e) {
      get().showBanner(String(e));
    }
  },

  async pickAndAttachFile(taskId) {
    const api = getBackend();
    if (!api) return;
    try {
      const path = await api.PickAttachmentFile();
      if (!path) return;
      const ws = await api.AddTaskLink(taskId, "", path);
      set({ workspace: ws });
      get().showBanner("已关联本地文件");
    } catch (e) {
      get().showBanner(String(e));
    }
  },

  async handleFilesDropped(paths) {
    const api = getBackend();
    if (!api || paths.length === 0) return;
    const expanded = get().expandedTaskId;
    try {
      if (expanded) {
        let ws = get().workspace;
        for (const p of paths) {
          ws = await api.AddTaskLink(expanded, "", p);
        }
        set({ workspace: ws });
        get().showBanner(`已将 ${paths.length} 个文件关联到当前任务`);
      } else {
        const listId = get().workspace.activeListId;
        for (const p of paths) {
          const base = p.replace(/\\/g, "/").split("/").filter(Boolean).pop() || p;
          const wsAfterCreate = await api.CreateTask({
            listId,
            title: `处理文件：${base}`,
            priority: "medium",
            notes: "",
            reminderEnabled: false,
            leadMinutes: 0,
          });
          // Find the newly created task (order 0 in active list) and attach the file path
          const created = wsAfterCreate.tasks.find(
            (t) => t.listId === listId && !t.completed && t.order === 0,
          );
          if (created) {
            const wsWithLink = await api.AddTaskLink(created.id, base, p);
            set({ workspace: wsWithLink });
          } else {
            set({ workspace: wsAfterCreate });
          }
        }
        get().showBanner(`已从拖入文件创建 ${paths.length} 条待办`);
      }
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
    set({
      settings: cfg,
      settingsOpen: false,
      edgeHidden: cfg.collapsed && cfg.collapseStyle === "capsule",
    });
  },

  async setCollapseStyle(style) {
    const api = getBackend();
    set((s) => ({ settings: { ...s.settings, collapseStyle: style } }));
    if (!api) return;
    const cfg = await api.SetCollapseStyle(style);
    set({
      settings: cfg,
      edgeHidden: cfg.collapsed && cfg.collapseStyle === "capsule",
    });
  },

  async setEdgePreview(open) {
    const api = getBackend();
    if (api) {
      await api.SetEdgePreview(open);
    }
  },

  async setAutoEdgeHide(enabled) {
    set((s) => ({
      settings: {
        ...s.settings,
        autoEdgeHide: enabled,
        edgeDocked: enabled ? s.settings.edgeDocked : false,
      },
      edgeHidden: enabled ? s.edgeHidden : false,
    }));
    const api = getBackend();
    if (!api) return;
    const cfg = await api.SetAutoEdgeHide(enabled);
    set({ settings: cfg });
  },

  async setEdgeHold(hold) {
    const api = getBackend();
    if (api) {
      await api.SetEdgeHold(hold);
    }
  },

  async undockEdge() {
    const api = getBackend();
    if (!api) return;
    const cfg = await api.UndockEdge();
    set({ settings: cfg, edgeHidden: false });
    get().showBanner("已解除贴边自动隐藏");
  },

  async anchorCorner(corner) {
    const api = getBackend();
    if (!api) return;
    try {
      const cfg = await api.AnchorCorner(corner);
      set({ settings: cfg, edgeHidden: false });
      get().showBanner("已对齐到指定屏幕位置");
    } catch (e) {
      get().showBanner(String(e));
    }
  },

  async setOpacity(opacity) {
    set((s) => ({ settings: { ...s.settings, opacity } }));
    const api = getBackend();
    if (!api) return;
    const cfg = await api.SetOpacity(opacity);
    set({ settings: cfg });
  },

  async setFocusOpaque(enabled) {
    set((s) => ({ settings: { ...s.settings, focusOpaque: enabled } }));
    const api = getBackend();
    if (!api) return;
    const cfg = await api.SetFocusOpaque(enabled);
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
