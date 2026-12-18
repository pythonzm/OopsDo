import { ChevronLeft, ChevronRight, Pin } from "lucide-react";
import { useAppStore } from "../store/useAppStore";

interface EdgeCapsuleProps {
  activeCount: number;
  overdueCount: number;
}

export function EdgeCapsule({ activeCount, overdueCount }: EdgeCapsuleProps) {
  const settings = useAppStore((s) => s.settings);
  const toggleCollapse = useAppStore((s) => s.toggleCollapse);
  const setEdgePreview = useAppStore((s) => s.setEdgePreview);

  const isTopmost = settings.pinMode === "topmost";
  const isLeft = settings.dockSide === "left";
  const dragClass = settings.positionLocked ? "" : "wails-drag";

  return (
    <div
      onMouseEnter={() => void setEdgePreview(true)}
      onClick={() => void toggleCollapse()}
      title="悬停速览待办，点击固定展开"
      className={`widget-shell ${dragClass} flex h-screen w-screen cursor-pointer flex-col items-center justify-between py-3 ${
        isLeft ? "rounded-r-2xl border-l-0" : "rounded-l-2xl border-r-0"
      }`}
    >
      <div className="flex flex-col items-center gap-1.5">
        <span
          className={`h-2 w-2 rounded-full ${
            overdueCount > 0
              ? "bg-rose-500 shadow-[0_0_8px_rgba(244,63,94,0.85)]"
              : isTopmost
                ? "bg-sky-400 shadow-[0_0_8px_rgba(56,189,248,0.8)]"
                : "bg-emerald-400"
          }`}
        />
        {isTopmost && <Pin className="h-3 w-3 text-sky-400" />}
      </div>

      <div className="flex flex-col items-center gap-1">
        <span className="text-[11px] font-bold leading-none text-[var(--text-primary)]">
          {activeCount}
        </span>
        <span className="text-[10px] leading-none text-[var(--text-muted)] [writing-mode:vertical-rl]">
          待办
        </span>
      </div>

      <div className="text-[var(--text-secondary)]">
        {isLeft ? <ChevronRight className="h-3.5 w-3.5" /> : <ChevronLeft className="h-3.5 w-3.5" />}
      </div>
    </div>
  );
}
