import { create } from "zustand";
import { formatUndoLabel, resolveLocale, translate, type MessageKey } from "../lib/i18n";
import { formatDueShort } from "../lib/sortTasks";
import { getBackend } from "../lib/wailsBridge";
import type {
  AnchorCorner,
  BootstrapState,
  CollapseStyle,
  CreateTaskInput,
  HotkeyConfig,
  HotkeyResult,
  LanguageMode,
  MCPClientStatus,
  PinMode,
  Settings,
  SortMode,
  SyncState,
  ThemeMode,
  UpdateInfo,
  UpdateTaskInput,
  WebDAVConfig,
  WorkspaceData,
} from "../types";

export interface FocusState {
  active: boolean;
  running: boolean;
  finished: boolean;
  mode: "work" | "break";
  taskId: string | null;
  taskTitle: string;
  durationSec: number;
  endAtMs: number | null;
  pausedRemainingSec: number;
  workDurationSec: number;
  savedWorkRemainingSec: number | null;
}

const INITIAL_FOCUS: FocusState = {
  active: false,
  running: false,
  finished: false,
  mode: "work",
  taskId: null,
  taskTitle: "",
  durationSec: 25 * 60,
  endAtMs: null,
  pausedRemainingSec: 25 * 60,
  workDurationSec: 25 * 60,
  savedWorkRemainingSec: null,
};

const FOCUS_STORAGE_KEY = "oopsdo:focus:v1";
const FOCUS_SOUND_KEY = "oopsdo:focusSound:v1";

function loadPersistedFocus(): FocusState {
  try {
    const raw = localStorage.getItem(FOCUS_STORAGE_KEY);
    if (!raw) return INITIAL_FOCUS;
    const parsed = JSON.parse(raw) as Partial<FocusState>;
    if (!parsed.active || parsed.finished) {
      localStorage.removeItem(FOCUS_STORAGE_KEY);
      return INITIAL_FOCUS;
    }
    if (parsed.running && parsed.endAtMs && parsed.endAtMs <= Date.now()) {
      localStorage.removeItem(FOCUS_STORAGE_KEY);
      return INITIAL_FOCUS;
    }
    return { ...INITIAL_FOCUS, ...parsed };
  } catch {
    return INITIAL_FOCUS;
  }
}

function savePersistedFocus(focus: FocusState) {
  try {
    if (!focus.active) {
      localStorage.removeItem(FOCUS_STORAGE_KEY);
    } else {
      localStorage.setItem(FOCUS_STORAGE_KEY, JSON.stringify(focus));
    }
  } catch {
    // ignore storage errors
  }
}

function loadFocusSoundEnabled(): boolean {
  try {
    const v = localStorage.getItem(FOCUS_SOUND_KEY);
    return v === null ? true : v === "1";
  } catch {
    return true;
  }
}

function playFocusChime() {
  try {
    const AudioCtx =
      window.AudioContext ||
      (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext;
    if (!AudioCtx) return;
    const ctx = new AudioCtx();
    const notes = [587.33, 880]; // D5 -> A5 gentle chime
    notes.forEach((freq, idx) => {
      const osc = ctx.createOscillator();
      const gain = ctx.createGain();
      osc.type = "sine";
      osc.frequency.value = freq;
      const start = ctx.currentTime + idx * 0.18;
      gain.gain.setValueAtTime(0.0001, start);
      gain.gain.exponentialRampToValueAtTime(0.14, start + 0.02);
      gain.gain.exponentialRampToValueAtTime(0.0001, start + 0.45);
      osc.connect(gain);
      gain.connect(ctx.destination);
      osc.start(start);
      osc.stop(start + 0.48);
    });
    window.setTimeout(() => {
      void ctx.close().catch(() => {});
    }, 1200);
  } catch {
    // ignore audio playback restrictions
  }
}

const DEFAULT_SETTINGS: Settings = {
  schemaVersion: 3,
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
  language: "auto",
  hotkeys: { quickAdd: "Ctrl+Alt+N", togglePin: "Ctrl+Alt+P" },
  autoStart: false,
  dataPath: "",
  webdav: {
    enabled: false,
    endpoint: "",
    username: "",
    password: "",
    intervalMinutes: 5,
  },
};

const INITIAL_SYNC_STATE: SyncState = { syncing: false };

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
  focus: FocusState;
  focusSoundEnabled: boolean;
  mcpClients: MCPClientStatus[];
  mcpSnippet: string;
  syncState: SyncState;
  appVersion: string;
  updateInfo: UpdateInfo | null;
  updateDismissed: boolean;

  init(): Promise<void>;
  setWorkspace(ws: WorkspaceData): void;
  setSettings(cfg: Settings): void;
  setEdgeHidden(hidden: boolean): void;
  setSystemDark(dark: boolean): void;
  setSyncState(ss: SyncState): void;
  setUpdateInfo(info: UpdateInfo | null): void;
  dismissUpdateBanner(): void;
  setExpandedTaskId(id: string | null): void;
  setSettingsOpen(open: boolean): void;
  setSearchOpen(open: boolean): void;
  setSearchQuery(query: string): void;
  setSearchAllLists(all: boolean): void;
  triggerQuickAddFocus(): void;
  showBanner(msg: string, withUndo?: boolean): void;
  dismissWarning(): Promise<void>;
  undo(): Promise<void>;

  // WebDAV Sync / Updates
  saveWebDAVConfig(cfg: WebDAVConfig): Promise<boolean>;
  testWebDAVConnection(cfg: WebDAVConfig): Promise<void>;
  syncWebDAVNow(): Promise<void>;
  checkForUpdates(manual?: boolean): Promise<void>;

  // Focus timer
  startFocus(taskId: string | null, taskTitle: string, minutes?: number, mode?: "work" | "break"): void;
  startBreak(minutes?: number): void;
  returnToFocus(): void;
  pauseFocus(): void;
  resumeFocus(): void;
  extendFocus(minutes: number): void;
  setFocusDuration(minutes: number): void;
  toggleFocusSound(): void;
  stopFocus(): void;
  completeFocusTick(): void;

  // MCP Installer
  refreshMCPClients(): Promise<void>;
  installMCPClient(id: string): Promise<void>;
  uninstallMCPClient(id: string): Promise<void>;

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
  setLanguage(lang: LanguageMode): Promise<void>;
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

function tr(get: () => AppStore, key: MessageKey, params?: Record<string, string | number>): string {
  return translate(resolveLocale(get().settings.language), key, params);
}

export function getFocusRemainingSec(focus: FocusState, nowMs = Date.now()): number {
  if (!focus.active) return 0;
  if (focus.finished) return 0;
  if (!focus.running || focus.endAtMs === null) {
    return Math.max(0, Math.ceil(focus.pausedRemainingSec));
  }
  return Math.max(0, Math.ceil((focus.endAtMs - nowMs) / 1000));
}

function buildResumedWorkFocus(f: FocusState): FocusState {
  const workDurationSec = Math.max(60, f.workDurationSec || 25 * 60);
  const resumeSec =
    f.savedWorkRemainingSec !== null && f.savedWorkRemainingSec > 0
      ? f.savedWorkRemainingSec
      : workDurationSec;
  return {
    active: true,
    running: true,
    finished: false,
    mode: "work",
    taskId: f.taskId,
    taskTitle: f.taskTitle,
    durationSec: Math.max(workDurationSec, resumeSec),
    endAtMs: Date.now() + resumeSec * 1000,
    pausedRemainingSec: resumeSec,
    workDurationSec,
    savedWorkRemainingSec: null,
  };
}

function applyBootstrap(set: (partial: Partial<AppStore>) => void, b: BootstrapState) {
  set({
    ready: true,
    workspace: b.workspace,
    settings: {
      ...DEFAULT_SETTINGS,
      ...b.settings,
      webdav: { ...DEFAULT_SETTINGS.webdav, ...(b.settings?.webdav ?? {}) },
    },
    resolvedDataPath: b.resolvedDataPath,
    systemDark: b.systemDark,
    warning: b.warning ?? "",
    hotkeyStatus: b.hotkeyStatus ?? {},
    canUndo: Boolean(b.canUndo),
    edgeHidden: Boolean(b.edgeHidden),
    syncState: b.syncState ?? INITIAL_SYNC_STATE,
    appVersion: b.appVersion || "0.2.0",
    updateInfo: b.updateInfo ?? null,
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
  focus: loadPersistedFocus(),
  focusSoundEnabled: loadFocusSoundEnabled(),
  mcpClients: [],
  mcpSnippet: "",
  syncState: INITIAL_SYNC_STATE,
  appVersion: "0.2.0",
  updateInfo: null,
  updateDismissed: false,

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
    const merged = { ...DEFAULT_SETTINGS, ...settings };
    set({ settings: merged });
    if (!prevDocked && merged.edgeDocked) {
      const sideKey: MessageKey =
        merged.dockSide === "left"
          ? "banner.sideLeft"
          : merged.dockSide === "top"
            ? "banner.sideTop"
            : "banner.sideRight";
      get().showBanner(tr(get, "banner.docked", { side: tr(get, sideKey) }));
    }
  },
  setEdgeHidden: (edgeHidden) => set({ edgeHidden }),
  setSystemDark: (systemDark) => set({ systemDark }),
  setSyncState: (syncState) => set({ syncState }),
  setUpdateInfo: (updateInfo) => set({ updateInfo, updateDismissed: false }),
  dismissUpdateBanner: () => set({ updateDismissed: true }),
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
      const locale = resolveLocale(get().settings.language);
      get().showBanner(
        tr(get, "banner.undone", { label: formatUndoLabel(locale, res.undoneLabel) }),
      );
    } catch {
      // Nothing to undo
    }
  },

  // --- Focus Timer ---

  startFocus(taskId, taskTitle, minutes = 25, mode = "work") {
    if (mode === "break") {
      get().startBreak(minutes);
      return;
    }
    const durationSec = Math.max(60, Math.round(minutes * 60));
    const endAtMs = Date.now() + durationSec * 1000;
    const next: FocusState = {
      active: true,
      running: true,
      finished: false,
      mode: "work",
      taskId,
      taskTitle,
      durationSec,
      endAtMs,
      pausedRemainingSec: durationSec,
      workDurationSec: durationSec,
      savedWorkRemainingSec: null,
    };
    savePersistedFocus(next);
    set({ focus: next });
    if (taskTitle) {
      get().showBanner(tr(get, "banner.focusStarted", { title: taskTitle }));
    }
  },

  startBreak(minutes = 5) {
    const f = get().focus;
    const breakSec = Math.max(60, Math.round(minutes * 60));
    const workDurationSec =
      f.active && f.mode === "work" ? Math.max(60, f.durationSec) : Math.max(60, f.workDurationSec || 25 * 60);
    let savedWorkRemainingSec: number | null = null;
    if (f.active && f.mode === "work" && !f.finished) {
      const rem = getFocusRemainingSec(f);
      savedWorkRemainingSec = rem > 0 ? rem : null;
    } else if (f.active && f.mode === "break") {
      savedWorkRemainingSec = f.savedWorkRemainingSec;
    }
    const next: FocusState = {
      active: true,
      running: true,
      finished: false,
      mode: "break",
      taskId: f.active ? f.taskId : null,
      taskTitle: f.active ? f.taskTitle : "",
      durationSec: breakSec,
      endAtMs: Date.now() + breakSec * 1000,
      pausedRemainingSec: breakSec,
      workDurationSec,
      savedWorkRemainingSec,
    };
    savePersistedFocus(next);
    set({ focus: next });
  },

  returnToFocus() {
    const f = get().focus;
    if (!f.active || f.mode !== "break") return;
    const next = buildResumedWorkFocus(f);
    savePersistedFocus(next);
    set({ focus: next });
  },

  pauseFocus() {
    const f = get().focus;
    if (!f.active || !f.running) return;
    const rem = getFocusRemainingSec(f);
    const next: FocusState = {
      ...f,
      running: false,
      endAtMs: null,
      pausedRemainingSec: rem,
    };
    savePersistedFocus(next);
    set({ focus: next });
  },

  resumeFocus() {
    const f = get().focus;
    if (!f.active || f.running || f.finished) return;
    const rem = Math.max(1, f.pausedRemainingSec);
    const next: FocusState = {
      ...f,
      running: true,
      endAtMs: Date.now() + rem * 1000,
    };
    savePersistedFocus(next);
    set({ focus: next });
  },

  extendFocus(minutes) {
    const f = get().focus;
    if (!f.active) return;
    const addSec = Math.round(minutes * 60);
    let next: FocusState;
    if (f.finished) {
      next = {
        ...f,
        running: true,
        finished: false,
        durationSec: addSec,
        endAtMs: Date.now() + addSec * 1000,
        pausedRemainingSec: addSec,
        workDurationSec: f.mode === "work" ? addSec : f.workDurationSec,
      };
    } else if (f.running && f.endAtMs !== null) {
      const nextDuration = f.durationSec + addSec;
      next = {
        ...f,
        durationSec: nextDuration,
        endAtMs: f.endAtMs + addSec * 1000,
        workDurationSec: f.mode === "work" ? nextDuration : f.workDurationSec,
      };
    } else {
      const nextDuration = f.durationSec + addSec;
      next = {
        ...f,
        durationSec: nextDuration,
        pausedRemainingSec: f.pausedRemainingSec + addSec,
        workDurationSec: f.mode === "work" ? nextDuration : f.workDurationSec,
      };
    }
    savePersistedFocus(next);
    set({ focus: next });
  },

  setFocusDuration(minutes) {
    const f = get().focus;
    const durationSec = Math.max(60, Math.round(minutes * 60));
    const next: FocusState = {
      ...f,
      active: true,
      running: true,
      finished: false,
      mode: "work",
      durationSec,
      endAtMs: Date.now() + durationSec * 1000,
      pausedRemainingSec: durationSec,
      workDurationSec: durationSec,
      savedWorkRemainingSec: null,
    };
    savePersistedFocus(next);
    set({ focus: next });
  },

  toggleFocusSound() {
    const next = !get().focusSoundEnabled;
    try {
      localStorage.setItem(FOCUS_SOUND_KEY, next ? "1" : "0");
    } catch {
      // ignore
    }
    set({ focusSoundEnabled: next });
  },

  stopFocus() {
    savePersistedFocus(INITIAL_FOCUS);
    set({ focus: INITIAL_FOCUS });
  },

  completeFocusTick() {
    const f = get().focus;
    if (!f.active || !f.running || f.finished || f.endAtMs === null) return;
    if (Date.now() < f.endAtMs) return;

    if (f.mode === "break") {
      const next = buildResumedWorkFocus(f);
      savePersistedFocus(next);
      set({ focus: next });
      if (get().focusSoundEnabled) {
        playFocusChime();
      }
      get().showBanner(tr(get, "banner.breakFinished"));
      const api = getBackend();
      if (api) {
        void api.NotifyFocusFinished(f.taskTitle, "break");
      }
      return;
    }

    savePersistedFocus(INITIAL_FOCUS);
    set({ focus: INITIAL_FOCUS });
    if (get().focusSoundEnabled) {
      playFocusChime();
    }
    get().showBanner(tr(get, "banner.focusFinished"));
    const api = getBackend();
    if (api) {
      void api.NotifyFocusFinished(f.taskTitle, "work");
    }
  },

  // --- MCP Installer ---

  async refreshMCPClients() {
    const api = getBackend();
    if (!api) return;
    try {
      const [clients, snippet] = await Promise.all([
        api.DetectMCPClients(),
        api.GetMCPConfigSnippet(),
      ]);
      set({ mcpClients: clients ?? [], mcpSnippet: snippet ?? "" });
    } catch (e) {
      get().showBanner(String(e));
    }
  },

  async installMCPClient(id) {
    const api = getBackend();
    if (!api) return;
    try {
      const updated = await api.InstallMCPClient(id);
      set((s) => ({
        mcpClients: s.mcpClients.map((c) => (c.id === updated.id ? updated : c)),
      }));
      get().showBanner(tr(get, "banner.mcpInstalled", { name: updated.name }));
    } catch (e) {
      get().showBanner(String(e));
    }
  },

  async uninstallMCPClient(id) {
    const api = getBackend();
    if (!api) return;
    try {
      const updated = await api.UninstallMCPClient(id);
      set((s) => ({
        mcpClients: s.mcpClients.map((c) => (c.id === updated.id ? updated : c)),
      }));
      get().showBanner(tr(get, "banner.mcpRemoved", { name: updated.name }));
    } catch (e) {
      get().showBanner(String(e));
    }
  },

  // --- WebDAV Sync / Updates ---

  async saveWebDAVConfig(dav) {
    const api = getBackend();
    if (!api) return false;
    try {
      const cfg = await api.SaveWebDAVConfig(dav);
      set({
        settings: {
          ...DEFAULT_SETTINGS,
          ...cfg,
          webdav: { ...DEFAULT_SETTINGS.webdav, ...(cfg.webdav ?? {}) },
        },
      });
      get().showBanner(tr(get, "banner.webdavSaved"));
      return true;
    } catch (e) {
      get().showBanner(String(e));
      return false;
    }
  },

  async testWebDAVConnection(dav) {
    const api = getBackend();
    if (!api) return;
    try {
      const url = await api.TestWebDAVConnection(dav);
      get().showBanner(tr(get, "banner.webdavTestOk", { url }));
    } catch (e) {
      get().showBanner(String(e));
    }
  },

  async syncWebDAVNow() {
    const api = getBackend();
    if (!api) return;
    try {
      const res = await api.SyncWebDAVNow();
      get().showBanner(
        tr(get, "banner.webdavSynced", { lists: res.listsCount, tasks: res.tasksCount }),
      );
    } catch (e) {
      get().showBanner(String(e));
    }
  },

  async checkForUpdates(manual = false) {
    const api = getBackend();
    if (!api) return;
    try {
      const info = await api.CheckForUpdates();
      set({ updateInfo: info, updateDismissed: false });
      if (manual) {
        if (info.hasUpdate) {
          get().showBanner(tr(get, "update.availableBanner", { ver: info.latestVersion }));
        } else {
          get().showBanner(tr(get, "update.upToDate", { ver: info.currentVersion }));
        }
      }
    } catch (e) {
      if (manual) get().showBanner(String(e));
    }
  },

  // --- Lists ---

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
      get().showBanner(tr(get, "banner.listDeleted"), true);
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

  // --- Tasks ---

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
      get().showBanner(tr(get, "banner.batchCreated", { count: inputs.length }), true);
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
      const prevTasks = get().workspace.tasks;
      const prevTask = prevTasks.find((t) => t.id === taskId);
      const prevIds = new Set(prevTasks.map((t) => t.id));
      const ws = await api.SetTaskCompleted(taskId, completed);
      const clearFocus = completed && get().focus.taskId === taskId;
      if (clearFocus) savePersistedFocus(INITIAL_FOCUS);
      set((s) => ({
        workspace: ws,
        canUndo: true,
        expandedTaskId: completed && s.expandedTaskId === taskId ? null : s.expandedTaskId,
        focus: clearFocus ? INITIAL_FOCUS : s.focus,
      }));
      if (completed) {
        const spawned =
          prevTask?.recurrence?.type
            ? ws.tasks.find((t) => !prevIds.has(t.id) && !t.completed)
            : undefined;
        const locale = resolveLocale(get().settings.language);
        const nextDue = spawned ? formatDueShort(spawned.dueAt, locale) : null;
        if (nextDue) {
          get().showBanner(tr(get, "banner.recurringCompleted", { next: nextDue.label }), true);
        } else {
          get().showBanner(tr(get, "banner.taskCompleted"), true);
        }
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
      const clearFocus = get().focus.taskId === taskId;
      if (clearFocus) savePersistedFocus(INITIAL_FOCUS);
      set((s) => ({
        workspace: ws,
        canUndo: true,
        expandedTaskId: s.expandedTaskId === taskId ? null : s.expandedTaskId,
        focus: clearFocus ? INITIAL_FOCUS : s.focus,
      }));
      get().showBanner(tr(get, "banner.taskDeleted"), true);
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
      get().showBanner(tr(get, "banner.completedCleared"), true);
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
        const day = tr(get, targetDay === "tomorrow" ? "date.tomorrow" : "date.today");
        get().showBanner(tr(get, "banner.rescheduled", { count: res.count, day }), true);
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
      get().showBanner(tr(get, "banner.snoozed", { minutes }));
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
      get().showBanner(tr(get, "banner.linkDeleted"), true);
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
      get().showBanner(tr(get, "banner.fileAttached"));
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
        get().showBanner(tr(get, "banner.filesAttached", { count: paths.length }));
      } else {
        const listId = get().workspace.activeListId;
        for (const p of paths) {
          const base = p.replace(/\\/g, "/").split("/").filter(Boolean).pop() || p;
          const wsAfterCreate = await api.CreateTask({
            listId,
            title: tr(get, "banner.fileTaskPrefix", { name: base }),
            priority: "medium",
            notes: "",
            reminderEnabled: false,
            leadMinutes: 0,
          });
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
        get().showBanner(tr(get, "banner.filesCreated", { count: paths.length }));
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

  // --- Widget & preferences ---

  async togglePinMode() {
    const api = getBackend();
    if (!api) return;
    const cfg = await api.TogglePinMode();
    set({ settings: { ...DEFAULT_SETTINGS, ...cfg } });
  },

  async setPinMode(mode) {
    const api = getBackend();
    if (!api) return;
    const cfg = await api.SetPinMode(mode);
    set({ settings: { ...DEFAULT_SETTINGS, ...cfg } });
  },

  async togglePositionLock() {
    const api = getBackend();
    if (!api) return;
    const cfg = await api.TogglePositionLock();
    set({ settings: { ...DEFAULT_SETTINGS, ...cfg } });
  },

  async toggleCollapse() {
    const api = getBackend();
    if (!api) return;
    const cfg = await api.ToggleCollapse();
    set({
      settings: { ...DEFAULT_SETTINGS, ...cfg },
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
      settings: { ...DEFAULT_SETTINGS, ...cfg },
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
    set({ settings: { ...DEFAULT_SETTINGS, ...cfg } });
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
    set({ settings: { ...DEFAULT_SETTINGS, ...cfg }, edgeHidden: false });
    get().showBanner(tr(get, "banner.undocked"));
  },

  async anchorCorner(corner) {
    const api = getBackend();
    if (!api) return;
    try {
      const cfg = await api.AnchorCorner(corner);
      set({ settings: { ...DEFAULT_SETTINGS, ...cfg }, edgeHidden: false });
      get().showBanner(tr(get, "banner.anchored"));
    } catch (e) {
      get().showBanner(String(e));
    }
  },

  async setOpacity(opacity) {
    set((s) => ({ settings: { ...s.settings, opacity } }));
    const api = getBackend();
    if (!api) return;
    const cfg = await api.SetOpacity(opacity);
    set({ settings: { ...DEFAULT_SETTINGS, ...cfg } });
  },

  async setFocusOpaque(enabled) {
    set((s) => ({ settings: { ...s.settings, focusOpaque: enabled } }));
    const api = getBackend();
    if (!api) return;
    const cfg = await api.SetFocusOpaque(enabled);
    set({ settings: { ...DEFAULT_SETTINGS, ...cfg } });
  },

  async setTheme(theme) {
    set((s) => ({ settings: { ...s.settings, theme } }));
    const api = getBackend();
    if (!api) return;
    const cfg = await api.SetTheme(theme);
    set({ settings: { ...DEFAULT_SETTINGS, ...cfg } });
  },

  async setLanguage(language) {
    set((s) => ({ settings: { ...s.settings, language } }));
    const api = getBackend();
    if (!api) return;
    const cfg = await api.SetLanguage(language);
    set({ settings: { ...DEFAULT_SETTINGS, ...cfg } });
  },

  async setAutoStart(enabled) {
    const api = getBackend();
    if (!api) return;
    try {
      const cfg = await api.SetAutoStart(enabled);
      set({ settings: { ...DEFAULT_SETTINGS, ...cfg } });
    } catch (e) {
      get().showBanner(tr(get, "banner.autoStartFailed", { err: String(e) }));
    }
  },

  async updateHotkeys(hk) {
    const api = getBackend();
    if (!api) return;
    try {
      const res = await api.UpdateHotkeys(hk);
      set({ settings: { ...DEFAULT_SETTINGS, ...res.settings }, hotkeyStatus: res.status });
      if (!res.status.quickAddErr && !res.status.togglePinErr) {
        get().showBanner(tr(get, "banner.hotkeysApplied"));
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
      if (dest) get().showBanner(tr(get, "banner.exported", { path: dest }));
    } catch (e) {
      get().showBanner(tr(get, "banner.exportFailed", { err: String(e) }));
    }
  },

  async importData() {
    const api = getBackend();
    if (!api) return;
    try {
      const ws = await api.ImportData();
      set({ workspace: ws });
      get().showBanner(tr(get, "banner.imported"));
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
      get().showBanner(tr(get, "banner.dataPathUpdated"));
    } catch (e) {
      get().showBanner(tr(get, "banner.dataPathFailed", { err: String(e) }));
    }
  },

  async sendTestToast() {
    const api = getBackend();
    if (!api) return;
    try {
      await api.SendTestToast();
      get().showBanner(tr(get, "banner.testToastSent"));
    } catch (e) {
      get().showBanner(tr(get, "banner.sendFailed", { err: String(e) }));
    }
  },
}));
