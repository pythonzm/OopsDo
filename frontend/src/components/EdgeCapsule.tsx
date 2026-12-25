import { ChevronDown, ChevronLeft, ChevronRight } from "lucide-react";
import { useT } from "../lib/i18n";
import { getFocusRemainingSec, useAppStore } from "../store/useAppStore";
import { formatClock } from "./FocusBar";

interface EdgeCapsuleProps {
  activeCount: number;
  overdueCount: number;
  needsInputCount: number;
  workingCount: number;
  nowMs: number;
}

export function EdgeCapsule({
  activeCount,
  overdueCount,
  needsInputCount,
  workingCount,
  nowMs,
}: EdgeCapsuleProps) {
  const { t } = useT();
  const settings = useAppStore((s) => s.settings);
  const focus = useAppStore((s) => s.focus);
  const toggleCollapse = useAppStore((s) => s.toggleCollapse);
  const undockEdge = useAppStore((s) => s.undockEdge);
  const setEdgePreview = useAppStore((s) => s.setEdgePreview);

  const isTopmost = settings.pinMode === "topmost";
  const side = settings.dockSide;
  const dragClass = settings.positionLocked ? "" : "wails-drag";

  const focusActive = focus.active && !focus.finished;
  const isBreak = focus.mode === "break";
  const focusRemainingSec = focusActive ? getFocusRemainingSec(focus, nowMs) : 0;
  const focusClock = formatClock(focusRemainingSec);
  const [focusMins, focusSecs] = focusClock.split(":");
  const focusTextClass = isBreak ? "text-[var(--success)]" : "text-[var(--accent)]";

  const handleClick = () => {
    if (settings.collapsed) {
      void toggleCollapse();
    } else {
      void undockEdge();
    }
  };

  const dotClass = focusActive
    ? isBreak
      ? `bg-emerald-400 ${focus.running ? "animate-pulse" : ""} shadow-[0_0_8px_rgba(52,211,153,0.95)]`
      : `bg-sky-400 ${focus.running ? "animate-pulse" : ""} shadow-[0_0_8px_rgba(56,189,248,0.95)]`
    : needsInputCount > 0
      ? "bg-amber-400 animate-pulse shadow-[0_0_8px_rgba(251,191,36,0.95)]"
      : overdueCount > 0
        ? "bg-rose-500 shadow-[0_0_8px_rgba(244,63,94,0.85)]"
        : workingCount > 0
          ? "bg-sky-400 animate-pulse shadow-[0_0_8px_rgba(56,189,248,0.8)]"
          : isTopmost
            ? "bg-sky-400 shadow-[0_0_8px_rgba(56,189,248,0.8)]"
            : "bg-emerald-400";

  const tooltip = focusActive ? t("capsule.focusTitle") : t("capsule.title");

  if (side === "top") {
    return (
      <div
        onMouseEnter={() => void setEdgePreview(true)}
        onClick={handleClick}
        title={tooltip}
        className={`widget-shell ${dragClass} flex h-screen w-screen cursor-pointer items-center justify-between gap-1.5 rounded-b-xl border-t-0 px-3`}
      >
        <span className={`h-2 w-2 shrink-0 rounded-full ${dotClass}`} />
        <span className="truncate font-mono text-[11px] font-medium tabular-nums text-[var(--text-primary)]">
          {focusActive
            ? `${focusClock}${focus.taskTitle ? ` · ${focus.taskTitle}` : ""}`
            : `OopsDo · ${activeCount}`}
        </span>
        <ChevronDown className="h-3 w-3 shrink-0 text-[var(--text-secondary)]" />
      </div>
    );
  }

  const isLeft = side === "left";
  return (
    <div
      onMouseEnter={() => void setEdgePreview(true)}
      onClick={handleClick}
      title={tooltip}
      className={`widget-shell ${dragClass} flex h-screen w-screen cursor-pointer flex-col items-center justify-between py-2.5 ${
        isLeft ? "rounded-r-xl border-l-0" : "rounded-l-xl border-r-0"
      }`}
    >
      <span className={`h-2 w-2 shrink-0 rounded-full ${dotClass}`} />

      {focusActive ? (
        <div
          className={`flex flex-col items-center font-mono leading-none tabular-nums ${focusTextClass}`}
        >
          <span
            className={`${focusMins.length >= 3 ? "text-[9px]" : "text-[11px]"} font-bold tracking-tight`}
          >
            {focusMins}
          </span>
          <span className="mt-0.5 text-[10px] font-medium opacity-75">{focusSecs}</span>
        </div>
      ) : (
        <span className="text-[11px] font-bold leading-none text-[var(--text-primary)]">
          {activeCount}
        </span>
      )}

      <div className="text-[var(--text-secondary)]">
        {isLeft ? <ChevronRight className="h-3 w-3" /> : <ChevronLeft className="h-3 w-3" />}
      </div>
    </div>
  );
}
