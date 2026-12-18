export type SortMode = "manual" | "priority" | "dueTime";
export type Priority = "high" | "medium" | "low";
export type PinMode = "desktop" | "topmost";
export type ThemeMode = "system" | "dark" | "light";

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
  expandedHeight: number;
  pinMode: PinMode;
  positionLocked: boolean;
  collapsed: boolean;
  opacity: number;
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
