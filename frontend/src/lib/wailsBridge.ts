import type {
  BootstrapState,
  CreateTaskInput,
  HotkeyConfig,
  HotkeyUpdateResponse,
  PickPathResult,
  Settings,
  UpdateTaskInput,
  WorkspaceData,
} from "../types";

interface GoAppBindings {
  Bootstrap(): Promise<BootstrapState>;
  DismissWarning(): Promise<void>;
  CreateList(name: string): Promise<WorkspaceData>;
  RenameList(listID: string, name: string): Promise<WorkspaceData>;
  DeleteList(listID: string): Promise<WorkspaceData>;
  SetActiveList(listID: string): Promise<WorkspaceData>;
  SetListSortMode(listID: string, mode: string): Promise<WorkspaceData>;
  CreateTask(input: CreateTaskInput): Promise<WorkspaceData>;
  UpdateTask(taskID: string, input: UpdateTaskInput): Promise<WorkspaceData>;
  SetTaskCompleted(taskID: string, completed: boolean): Promise<WorkspaceData>;
  DeleteTask(taskID: string): Promise<WorkspaceData>;
  ClearCompleted(listID: string): Promise<WorkspaceData>;
  ReorderTasks(listID: string, orderedIDs: string[]): Promise<WorkspaceData>;
  SnoozeTask(taskID: string, minutes: number): Promise<WorkspaceData>;
  AddSubtask(taskID: string, title: string): Promise<WorkspaceData>;
  ToggleSubtask(taskID: string, subtaskID: string, completed: boolean): Promise<WorkspaceData>;
  UpdateSubtaskTitle(taskID: string, subtaskID: string, title: string): Promise<WorkspaceData>;
  DeleteSubtask(taskID: string, subtaskID: string): Promise<WorkspaceData>;
  ReorderSubtasks(taskID: string, orderedIDs: string[]): Promise<WorkspaceData>;
  TogglePinMode(): Promise<Settings>;
  SetPinMode(mode: string): Promise<Settings>;
  TogglePositionLock(): Promise<Settings>;
  ToggleCollapse(): Promise<Settings>;
  SetOpacity(opacity: number): Promise<Settings>;
  SetTheme(theme: string): Promise<Settings>;
  SetAutoStart(enabled: boolean): Promise<Settings>;
  UpdateHotkeys(cfg: HotkeyConfig): Promise<HotkeyUpdateResponse>;
  HideToTray(): Promise<void>;
  QuitApp(): Promise<void>;
  ExportData(): Promise<string>;
  ImportData(): Promise<WorkspaceData>;
  PickDataFolder(): Promise<PickPathResult>;
  SwitchDataPath(newPath: string, loadExisting: boolean): Promise<BootstrapState>;
  SendTestToast(): Promise<void>;
}

interface WailsRuntime {
  EventsOn(eventName: string, callback: (...data: unknown[]) => void): () => void;
}

declare global {
  interface Window {
    go?: {
      app?: {
        App?: GoAppBindings;
      };
    };
    runtime?: WailsRuntime;
  }
}

export function getBackend(): GoAppBindings | null {
  return window.go?.app?.App ?? null;
}

export function onWailsEvent<T = unknown>(
  eventName: string,
  handler: (payload: T) => void,
): () => void {
  const rt = window.runtime;
  if (!rt?.EventsOn) {
    return () => {};
  }
  return rt.EventsOn(eventName, (payload: unknown) => {
    handler(payload as T);
  });
}
