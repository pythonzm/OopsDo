import { ChevronDown, ChevronLeft, ChevronRight } from "lucide-react";
import { useAppStore } from "../store/useAppStore";

interface EdgeCapsuleProps {
  activeCount: number;
  overdueCount: number;
}

export function EdgeCapsule({ activeCount, overdueCount }: EdgeCapsuleProps) {
  const settings = useAppStore((s) => s.settings);
  const toggleCollapse = useAppStore((s) => s.toggleCollapse);
  const undockEdge = useAppStore((s) => s.undockEdge);
  const setEdgePreview = useAppStore((s) => s.setEdgePreview);

  const isTopmost = settings.pinMode === "topmost";
  const side = settings.dockSide;
  const dragClass = settings.positionLocked ? "" : "wails-drag";

  const handleClick = () => {
    if (settings.collapsed) {
      void toggleCollapse();
    } else {
      void undockEdge();
    }
  };

  const dotClass =
    overdueCount > 0
      ? "bg-rose-500 shadow-[0_0_8px_rgba(244,63,94,0.85)]"
      : isTopmost
        ? "bg-sky-400 shadow-[0_0_8px_rgba(56,189,248,0.8)]"
        : "bg-emerald-400";

  if (side === "top") {
    return (
      <div
        onMouseEnter={() => void setEdgePreview(true)}
        onClick={handleClick}
        title="悬停滑出待办，点击取消贴边并展开"
        className={`widget-shell ${dragClass} flex h-screen w-screen cursor-pointer items-center justify-between rounded-b-xl border-t-0 px-3`}
      >
        <span className={`h-2 w-2 shrink-0 rounded-full ${dotClass}`} />
        <span className="text-[11px] font-medium text-[var(--text-primary)]">
          PinTodo · {activeCount}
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
      title="悬停滑出待办，点击取消贴边并展开"
      className={`widget-shell ${dragClass} flex h-screen w-screen cursor-pointer flex-col items-center justify-between py-2.5 ${
        isLeft ? "rounded-r-xl border-l-0" : "rounded-l-xl border-r-0"
      }`}
    >
      <span className={`h-2 w-2 shrink-0 rounded-full ${dotClass}`} />

      <span className="text-[11px] font-bold leading-none text-[var(--text-primary)]">
        {activeCount}
      </span>

      <div className="text-[var(--text-secondary)]">
        {isLeft ? <ChevronRight className="h-3 w-3" /> : <ChevronLeft className="h-3 w-3" />}
      </div>
    </div>
  );
}
