export type SortMode = "manual" | "priority" | "dueTime";
export type Priority = "high" | "medium" | "low";
export type PinMode = "desktop" | "topmost";
export type ThemeMode = "system" | "dark" | "light";
export type CollapseStyle = "bar" | "capsule";
export type AnchorCorner =
  | "top-left"
  | "top-right"
  | "bottom-left"
  | "bottom-right"
  | "center";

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
  reminder: Reminder;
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
  hotkeys: HotkeyConfig;
  autoStart: boolean;
  dataPath: string;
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
  reminderEnabled: boolean;
  leadMinutes: number;
}

export interface UpdateTaskInput {
  title?: string;
  priority?: Priority;
  notes?: string;
  dueAtSet?: boolean;
  dueAt?: string | null;
  reminderEnabled?: boolean;
  leadMinutes?: number;
}

export interface HotkeyUpdateResponse {
  settings: Settings;
  status: HotkeyResult;
}

export interface PickPathResult {
  path: string;
  exists: boolean;
}
