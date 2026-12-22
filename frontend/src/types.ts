export type SortMode = "manual" | "priority" | "dueTime";
export type Priority = "high" | "medium" | "low";
export type PinMode = "desktop" | "topmost";
export type ThemeMode = "system" | "dark" | "light";
export type LanguageMode = "auto" | "zh" | "en";
export type CollapseStyle = "bar" | "capsule";
export type RecurrenceType = "" | "daily" | "weekdays" | "weekly" | "monthly" | "interval";
export type AgentState = "" | "working" | "needs_input";
export type AnchorCorner =
  | "top-left"
  | "top-right"
  | "bottom-left"
  | "bottom-right"
  | "center";

export interface RecurrenceRule {
  type: RecurrenceType;
  intervalDays?: number;
}

export interface WebDAVConfig {
  enabled: boolean;
  endpoint: string;
  username: string;
  password: string;
  intervalMinutes: number;
}

export interface PurchaseLinks {
  zh: string;
  en: string;
}

export interface LicenseStatus {
  tier: "free" | "pro";
  active: boolean;
  maskedKey?: string;
  email?: string;
  channel?: string;
  expiresAt?: number;
  error?: string;
}

export interface SyncState {
  syncing: boolean;
  lastSyncAt?: string;
  lastError?: string;
}

export interface SyncResult {
  syncedAt: string;
  remoteExisted: boolean;
  mergedChanged: boolean;
  uploaded: boolean;
  listsCount: number;
  tasksCount: number;
  resolvedUrl: string;
}

export interface UpdateInfo {
  currentVersion: string;
  latestVersion: string;
  hasUpdate: boolean;
  releaseUrl?: string;
  downloadUrl?: string;
  releaseNotes?: string;
  publishedAt?: string;
}

export interface MCPClientStatus {
  id: string;
  name: string;
  configPath: string;
  detected: boolean;
  installed: boolean;
  needsUpdate: boolean;
}

export interface TaskLink {
  id: string;
  label: string;
  target: string;
}

export interface TaskList {
  id: string;
  name: string;
  sortMode: SortMode;
  order: number;
  createdAt: string;
  updatedAt: string;
}

export interface Subtask {
  id: string;
  title: string;
  completed: boolean;
  order: number;
}

export interface Reminder {
  enabled: boolean;
  leadMinutes: number;
  remindAt?: string | null;
  notifiedAt?: string | null;
  snoozedUntil?: string | null;
}

export interface Task {
  id: string;
  listId: string;
  title: string;
  completed: boolean;
  completedAt?: string | null;
  priority: Priority;
  notes: string;
  subtasks: Subtask[];
  links?: TaskLink[];
  dueAt?: string | null;
  recurrence?: RecurrenceRule | null;
  reminder: Reminder;
  agentState?: AgentState;
  agentSource?: string;
  order: number;
  createdAt: string;
  updatedAt: string;
}

export interface WorkspaceData {
  schemaVersion: number;
  activeListId: string;
  lists: TaskList[];
  tasks: Task[];
}

export interface WindowBounds {
  x: number;
  y: number;
  width: number;
  height: number;
}

export interface HotkeyConfig {
  quickAdd: string;
  togglePin: string;
}

export interface Settings {
  schemaVersion: number;
  bounds: WindowBounds;
  expandedBounds: WindowBounds;
  expandedHeight: number;
  pinMode: PinMode;
  positionLocked: boolean;
  collapsed: boolean;
  collapseStyle: CollapseStyle;
  autoEdgeHide: boolean;
  edgeDocked: boolean;
  dockSide: "left" | "right" | "top";
  opacity: number;
  focusOpaque: boolean;
  theme: ThemeMode;
  language: LanguageMode;
  hotkeys: HotkeyConfig;
  autoStart: boolean;
  dataPath: string;
  webdav: WebDAVConfig;
  licenseKey?: string;
}

export interface HotkeyResult {
  quickAddErr?: string;
  togglePinErr?: string;
}

export interface BootstrapState {
  workspace: WorkspaceData;
  settings: Settings;
  resolvedDataPath: string;
  systemDark: boolean;
  warning?: string;
  hotkeyStatus: HotkeyResult;
  canUndo: boolean;
  edgeHidden: boolean;
  license: LicenseStatus;
  purchaseLinks?: PurchaseLinks;
  syncState: SyncState;
  appVersion: string;
  updateInfo?: UpdateInfo | null;
}

export interface UndoResponse {
  workspace: WorkspaceData;
  undoneLabel: string;
  canUndo: boolean;
}

export interface RescheduleResponse {
  workspace: WorkspaceData;
  count: number;
}

export interface CreateTaskInput {
  listId: string;
  title: string;
  priority: Priority;
  notes: string;
  dueAt?: string | null;
  recurrence?: RecurrenceRule | null;
  reminderEnabled: boolean;
  leadMinutes: number;
  agentState?: AgentState;
  agentSource?: string;
}

export interface UpdateTaskInput {
  title?: string;
  priority?: Priority;
  notes?: string;
  dueAtSet?: boolean;
  dueAt?: string | null;
  recurrenceSet?: boolean;
  recurrence?: RecurrenceRule | null;
  reminderEnabled?: boolean;
  leadMinutes?: number;
  agentStateSet?: boolean;
  agentState?: AgentState;
  agentSource?: string;
}

export interface HotkeyUpdateResponse {
  settings: Settings;
  status: HotkeyResult;
}

export interface PickPathResult {
  path: string;
  exists: boolean;
}
