import {
  ChevronDown,
  ChevronUp,
  Lock,
  Minus,
  Pin,
  PinOff,
  Search,
  Settings as SettingsIcon,
  Unlock,
} from "lucide-react";
import { useAppStore } from "../store/useAppStore";

interface HeaderBarProps {
  activeListName: string;
  activeCount: number;
}

export function HeaderBar({ activeListName, activeCount }: HeaderBarProps) {
  const settings = useAppStore((s) => s.settings);
  const edgePreviewOpen = useAppStore((s) => s.edgePreviewOpen);
  const togglePinMode = useAppStore((s) => s.togglePinMode);
  const togglePositionLock = useAppStore((s) => s.togglePositionLock);
  const toggleCollapse = useAppStore((s) => s.toggleCollapse);
  const setSettingsOpen = useAppStore((s) => s.setSettingsOpen);
  const settingsOpen = useAppStore((s) => s.settingsOpen);
  const searchOpen = useAppStore((s) => s.searchOpen);
  const setSearchOpen = useAppStore((s) => s.setSearchOpen);
  const hideToTray = useAppStore((s) => s.hideToTray);

  const isTopmost = settings.pinMode === "topmost";
  const showFullControls = !settings.collapsed || edgePreviewOpen;
  const dragClass = settings.positionLocked || edgePreviewOpen ? "" : "wails-drag";

  return (
    <header
      onDoubleClick={() => void toggleCollapse()}
      className={`${dragClass} flex h-[44px] shrink-0 items-center justify-between border-b border-[var(--border-subtle)] px-3`}
    >
      <div className="flex min-w-0 items-center gap-2">
        <span
          className={`h-2 w-2 shrink-0 rounded-full transition-colors ${
            isTopmost ? "bg-sky-400 shadow-[0_0_8px_rgba(56,189,248,0.8)]" : "bg-emerald-400/80"
          }`}
          title={isTopmost ? "始终置顶模式" : "桌面贴合模式"}
        />
        <span className="truncate text-[13px] font-semibold tracking-tight">
          {settings.collapsed ? activeListName : "PinTodo"}
        </span>
        <span className="rounded-full bg-[var(--panel-elevated)] px-1.5 py-0.5 text-[10px] font-medium text-[var(--text-secondary)]">
          {activeCount}
        </span>
        {isTopmost && (
          <span className="hidden rounded bg-sky-500/20 px-1.5 py-0.5 text-[10px] font-medium text-sky-400 sm:inline">
            置顶
          </span>
        )}
      </div>

      <div
        className="wails-no-drag flex items-center gap-0.5"
        onDoubleClick={(e) => e.stopPropagation()}
      >
        {showFullControls && (
          <button
            type="button"
            onClick={() => {
              setSettingsOpen(false);
              setSearchOpen(!searchOpen);
            }}
            title="搜索过滤 (Ctrl+F)"
            className={`flex h-7 w-7 items-center justify-center rounded-md transition-colors ${
              searchOpen
                ? "bg-[var(--accent-soft)] text-[var(--accent)]"
                : "text-[var(--text-secondary)] hover:bg-[var(--panel-hover)] hover:text-[var(--text-primary)]"
            }`}
          >
            <Search className="h-3.5 w-3.5" />
          </button>
        )}

        <button
          type="button"
          onClick={() => void togglePinMode()}
          title={isTopmost ? "当前：始终置顶（点击切回桌面贴合）" : "当前：桌面贴合（点击切换始终置顶）"}
          className={`flex h-7 w-7 items-center justify-center rounded-md transition-colors ${
            isTopmost
              ? "bg-sky-500/20 text-sky-400 hover:bg-sky-500/30"
              : "text-[var(--text-secondary)] hover:bg-[var(--panel-hover)] hover:text-[var(--text-primary)]"
          }`}
        >
          {isTopmost ? <Pin className="h-3.5 w-3.5" /> : <PinOff className="h-3.5 w-3.5" />}
        </button>

        <button
          type="button"
          onClick={() => void togglePositionLock()}
          title={settings.positionLocked ? "位置已锁定（点击解锁拖动与缩放）" : "锁定位置（防止误拖缩放）"}
          className={`flex h-7 w-7 items-center justify-center rounded-md transition-colors ${
            settings.positionLocked
              ? "bg-amber-500/20 text-amber-400 hover:bg-amber-500/30"
              : "text-[var(--text-secondary)] hover:bg-[var(--panel-hover)] hover:text-[var(--text-primary)]"
          }`}
        >
          {settings.positionLocked ? (
            <Lock className="h-3.5 w-3.5" />
          ) : (
            <Unlock className="h-3.5 w-3.5" />
          )}
        </button>

        <button
          type="button"
          onClick={() => void toggleCollapse()}
          title={
            settings.collapsed
              ? "固定展开面板"
              : settings.collapseStyle === "capsule"
                ? "折叠为边缘胶囊"
                : "折叠成标题栏"
          }
          className="flex h-7 w-7 items-center justify-center rounded-md text-[var(--text-secondary)] transition-colors hover:bg-[var(--panel-hover)] hover:text-[var(--text-primary)]"
        >
          {settings.collapsed ? (
            <ChevronDown className="h-3.5 w-3.5" />
          ) : (
            <ChevronUp className="h-3.5 w-3.5" />
          )}
        </button>

        {showFullControls && (
          <button
            type="button"
            onClick={() => setSettingsOpen(!settingsOpen)}
            title="设置"
            className={`flex h-7 w-7 items-center justify-center rounded-md transition-colors ${
              settingsOpen
                ? "bg-[var(--accent-soft)] text-[var(--accent)]"
                : "text-[var(--text-secondary)] hover:bg-[var(--panel-hover)] hover:text-[var(--text-primary)]"
            }`}
          >
            <SettingsIcon className="h-3.5 w-3.5" />
          </button>
        )}

        <button
          type="button"
          onClick={() => void hideToTray()}
          title="隐藏到系统托盘"
          className="flex h-7 w-7 items-center justify-center rounded-md text-[var(--text-secondary)] transition-colors hover:bg-[var(--panel-hover)] hover:text-[var(--text-primary)]"
        >
          <Minus className="h-3.5 w-3.5" />
        </button>
      </div>
    </header>
  );
}
