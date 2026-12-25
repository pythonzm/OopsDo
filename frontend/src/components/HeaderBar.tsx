import {
  ChevronDown,
  ChevronUp,
  Lock,
  Minus,
  Pin,
  PinOff,
  Search,
  Settings as SettingsIcon,
  Timer,
  Unlock,
} from "lucide-react";
import { useT } from "../lib/i18n";
import { getFocusRemainingSec, useAppStore } from "../store/useAppStore";
import { formatClock } from "./FocusBar";

interface HeaderBarProps {
  activeListName: string;
  activeCount: number;
  nowMs: number;
}

export function HeaderBar({ activeListName, activeCount, nowMs }: HeaderBarProps) {
  const { t } = useT();
  const settings = useAppStore((s) => s.settings);
  const edgeHidden = useAppStore((s) => s.edgeHidden);
  const togglePinMode = useAppStore((s) => s.togglePinMode);
  const togglePositionLock = useAppStore((s) => s.togglePositionLock);
  const toggleCollapse = useAppStore((s) => s.toggleCollapse);
  const undockEdge = useAppStore((s) => s.undockEdge);
  const setSettingsOpen = useAppStore((s) => s.setSettingsOpen);
  const settingsOpen = useAppStore((s) => s.settingsOpen);
  const searchOpen = useAppStore((s) => s.searchOpen);
  const setSearchOpen = useAppStore((s) => s.setSearchOpen);
  const focus = useAppStore((s) => s.focus);
  const startFocus = useAppStore((s) => s.startFocus);
  const stopFocus = useAppStore((s) => s.stopFocus);
  const hideToTray = useAppStore((s) => s.hideToTray);

  const isTopmost = settings.pinMode === "topmost";
  const showFullControls = !settings.collapsed || !edgeHidden;
  // Always keep header draggable when unlocked so users can drag an edge-docked window back to the desktop.
  const dragClass = settings.positionLocked ? "" : "wails-drag";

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
          title={isTopmost ? t("header.pinTopmost") : t("header.pinDesktop")}
        />
        <span className="truncate text-[13px] font-semibold tracking-tight">
          {settings.collapsed ? activeListName : "OopsDo"}
        </span>
        <span className="rounded-full bg-[var(--panel-elevated)] px-1.5 py-0.5 text-[10px] font-medium text-[var(--text-secondary)]">
          {activeCount}
        </span>
        {settings.collapsed && settings.collapseStyle === "bar" && focus.active && (
          <span
            className={`shrink-0 rounded px-1.5 py-0.5 font-mono text-[10px] font-bold tabular-nums ${
              focus.mode === "break"
                ? "bg-[var(--success-soft)] text-[var(--success)]"
                : "bg-[var(--accent-soft)] text-[var(--accent)]"
            }`}
            title={
              focus.taskTitle || (focus.mode === "break" ? t("focus.break") : t("focus.work"))
            }
          >
            {formatClock(getFocusRemainingSec(focus, nowMs))}
          </span>
        )}
        {settings.edgeDocked && (
          <button
            type="button"
            onClick={(e) => {
              e.stopPropagation();
              void undockEdge();
            }}
            title={t("header.edgeDockedTitle")}
            className="wails-no-drag rounded bg-emerald-500/20 px-1.5 py-0.5 text-[10px] font-medium text-emerald-400 hover:bg-emerald-500/30"
          >
            {t("header.edgeDockedBadge")}
          </button>
        )}
        {isTopmost && (
          <span className="hidden rounded bg-sky-500/20 px-1.5 py-0.5 text-[10px] font-medium text-sky-400 sm:inline">
            {t("header.pinTopmostBadge")}
          </span>
        )}
      </div>

      <div
        className="wails-no-drag flex items-center gap-0.5"
        onDoubleClick={(e) => e.stopPropagation()}
      >
        {showFullControls && (
          <>
            <button
              type="button"
              onClick={() => {
                if (focus.active) {
                  stopFocus();
                } else {
                  setSettingsOpen(false);
                  startFocus(null, "", 25, "work");
                }
              }}
              title={focus.active ? t("header.focusActiveTitle") : t("header.focusTitle")}
              className={`flex h-7 w-7 items-center justify-center rounded-md transition-colors ${
                focus.active
                  ? "bg-sky-500/20 text-sky-400 hover:bg-sky-500/30"
                  : "text-[var(--text-secondary)] hover:bg-[var(--panel-hover)] hover:text-[var(--text-primary)]"
              }`}
            >
              <Timer className={`h-3.5 w-3.5 ${focus.running ? "animate-pulse" : ""}`} />
            </button>

            <button
              type="button"
              onClick={() => {
                setSettingsOpen(false);
                setSearchOpen(!searchOpen);
              }}
              title={t("header.searchTitle")}
              className={`flex h-7 w-7 items-center justify-center rounded-md transition-colors ${
                searchOpen
                  ? "bg-[var(--accent-soft)] text-[var(--accent)]"
                  : "text-[var(--text-secondary)] hover:bg-[var(--panel-hover)] hover:text-[var(--text-primary)]"
              }`}
            >
              <Search className="h-3.5 w-3.5" />
            </button>
          </>
        )}

        <button
          type="button"
          onClick={() => void togglePinMode()}
          title={isTopmost ? t("header.pinToggleToDesktop") : t("header.pinToggleToTopmost")}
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
          title={settings.positionLocked ? t("header.lockUnlockTitle") : t("header.lockTitle")}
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
              ? t("header.collapseExpand")
              : settings.collapseStyle === "capsule"
                ? t("header.collapseCapsule")
                : t("header.collapseBar")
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
            title={t("header.settings")}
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
          title={t("header.hideToTray")}
          className="flex h-7 w-7 items-center justify-center rounded-md text-[var(--text-secondary)] transition-colors hover:bg-[var(--panel-hover)] hover:text-[var(--text-primary)]"
        >
          <Minus className="h-3.5 w-3.5" />
        </button>
      </div>
    </header>
  );
}
