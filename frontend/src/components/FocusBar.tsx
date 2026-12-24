import { Check, Coffee, Pause, Play, Plus, Square, Timer, Volume2, VolumeX } from "lucide-react";
import { useT } from "../lib/i18n";
import { getFocusRemainingSec, useAppStore } from "../store/useAppStore";

interface FocusBarProps {
  nowMs: number;
}

const FOCUS_PRESETS = [15, 25, 45];

export function formatClock(totalSec: number): string {
  const s = Math.max(0, Math.floor(totalSec));
  const m = Math.floor(s / 60);
  const rem = s % 60;
  return `${String(m).padStart(2, "0")}:${String(rem).padStart(2, "0")}`;
}

export function FocusBar({ nowMs }: FocusBarProps) {
  const { t } = useT();
  const focus = useAppStore((s) => s.focus);
  const focusSoundEnabled = useAppStore((s) => s.focusSoundEnabled);
  const pauseFocus = useAppStore((s) => s.pauseFocus);
  const resumeFocus = useAppStore((s) => s.resumeFocus);
  const extendFocus = useAppStore((s) => s.extendFocus);
  const setFocusDuration = useAppStore((s) => s.setFocusDuration);
  const toggleFocusSound = useAppStore((s) => s.toggleFocusSound);
  const stopFocus = useAppStore((s) => s.stopFocus);
  const startBreak = useAppStore((s) => s.startBreak);
  const returnToFocus = useAppStore((s) => s.returnToFocus);
  const setTaskCompleted = useAppStore((s) => s.setTaskCompleted);

  if (!focus.active) return null;

  const remainingSec = getFocusRemainingSec(focus, nowMs);
  const progress =
    focus.durationSec > 0
      ? Math.min(100, Math.max(0, ((focus.durationSec - remainingSec) / focus.durationSec) * 100))
      : 100;

  const isBreak = focus.mode === "break";
  const hasSavedWork =
    focus.savedWorkRemainingSec !== null && focus.savedWorkRemainingSec > 0;
  const nextWorkMins = Math.max(1, Math.round((focus.workDurationSec || 25 * 60) / 60));
  const titleLabel = isBreak
    ? focus.taskTitle
      ? `${t("focus.break")} · ${focus.taskTitle}`
      : t("focus.break")
    : focus.taskTitle || t("focus.work");
  const accentText = isBreak ? "text-emerald-400" : "text-sky-400";
  const accentBar = isBreak ? "bg-emerald-400" : "bg-sky-400";
  const shellBorder = focus.finished
    ? "border-emerald-400/50 bg-emerald-500/15"
    : isBreak
      ? "border-emerald-400/35 bg-emerald-500/10"
      : "border-sky-400/35 bg-sky-500/12";

  return (
    <div className={`mx-2.5 mt-1.5 shrink-0 overflow-hidden rounded-lg border ${shellBorder}`}>
      <div className="flex items-center gap-2 px-2.5 py-1.5 text-[11px]">
        <div className={`flex items-center gap-1 font-mono text-xs font-bold ${accentText}`}>
          {isBreak ? (
            <Coffee className="h-3.5 w-3.5 shrink-0" />
          ) : (
            <Timer
              className={`h-3.5 w-3.5 shrink-0 ${focus.running ? "animate-pulse" : ""}`}
            />
          )}
          <span>{formatClock(remainingSec)}</span>
        </div>

        <span
          className="min-w-0 flex-1 truncate text-[11px] font-medium text-[var(--text-primary)]"
          title={titleLabel}
        >
          {titleLabel}
        </span>

        <div className="flex shrink-0 items-center gap-1">
          {focus.finished ? (
            <>
              {isBreak ? (
                <button
                  type="button"
                  onClick={returnToFocus}
                  className="rounded bg-sky-500/25 px-1.5 py-0.5 text-[10px] font-medium text-sky-200 hover:bg-sky-500/40"
                >
                  {hasSavedWork ? t("focus.resumeWork") : t("focus.nextWork")}
                </button>
              ) : (
                <button
                  type="button"
                  onClick={() => startBreak(5)}
                  className="rounded bg-emerald-500/25 px-1.5 py-0.5 text-[10px] font-medium text-emerald-300 hover:bg-emerald-500/40"
                >
                  {t("focus.startBreak")}
                </button>
              )}
              {focus.taskId && !isBreak && (
                <button
                  type="button"
                  onClick={() => void setTaskCompleted(focus.taskId!, true)}
                  title={t("focus.completeTask")}
                  className="inline-flex items-center gap-0.5 rounded bg-sky-500/25 px-1.5 py-0.5 text-[10px] font-medium text-sky-200 hover:bg-sky-500/40"
                >
                  <Check className="h-3 w-3" />
                  <span>{t("focus.completeTask")}</span>
                </button>
              )}
            </>
          ) : (
            <>
              <button
                type="button"
                onClick={() => (focus.running ? pauseFocus() : resumeFocus())}
                title={focus.running ? t("focus.pause") : t("focus.resume")}
                className="flex h-5 w-5 items-center justify-center rounded bg-white/10 text-[var(--text-primary)] hover:bg-white/20"
              >
                {focus.running ? (
                  <Pause className="h-3 w-3" />
                ) : (
                  <Play className="h-3 w-3" />
                )}
              </button>

              <button
                type="button"
                onClick={() => extendFocus(5)}
                title={t("focus.plus5")}
                className="inline-flex h-5 items-center gap-0.5 rounded bg-white/10 px-1.5 text-[10px] text-[var(--text-secondary)] hover:bg-white/20 hover:text-[var(--text-primary)]"
              >
                <Plus className="h-2.5 w-2.5" />
                <span>5m</span>
              </button>

              {focus.taskId && !isBreak && (
                <button
                  type="button"
                  onClick={() => void setTaskCompleted(focus.taskId!, true)}
                  title={t("focus.completeTask")}
                  className="flex h-5 w-5 items-center justify-center rounded bg-emerald-500/20 text-emerald-300 hover:bg-emerald-500/35"
                >
                  <Check className="h-3 w-3" />
                </button>
              )}
            </>
          )}

          <button
            type="button"
            onClick={toggleFocusSound}
            title={focusSoundEnabled ? t("focus.soundOn") : t("focus.soundOff")}
            className="flex h-5 w-5 items-center justify-center rounded text-[var(--text-muted)] hover:bg-white/15 hover:text-[var(--text-primary)]"
          >
            {focusSoundEnabled ? (
              <Volume2 className="h-3 w-3" />
            ) : (
              <VolumeX className="h-3 w-3 opacity-60" />
            )}
          </button>

          <button
            type="button"
            onClick={stopFocus}
            title={t("focus.stop")}
            className="flex h-5 w-5 items-center justify-center rounded text-[var(--text-muted)] hover:bg-rose-500/20 hover:text-rose-400"
          >
            <Square className="h-2.5 w-2.5" />
          </button>
        </div>
      </div>

      {!focus.finished && (
        <div className="flex items-center justify-between border-t border-white/5 px-2.5 py-1 text-[10px]">
          {isBreak ? (
            <>
              <span className="font-mono text-[var(--text-muted)] tabular-nums">
                {hasSavedWork
                  ? t("focus.savedWork", { time: formatClock(focus.savedWorkRemainingSec!) })
                  : t("focus.nextWorkHint", { minutes: nextWorkMins })}
              </span>
              <button
                type="button"
                onClick={returnToFocus}
                className="rounded bg-sky-500/20 px-1.5 py-0.5 font-medium text-sky-400 hover:bg-sky-500/35"
              >
                {hasSavedWork ? t("focus.resumeWork") : t("focus.nextWork")}
              </button>
            </>
          ) : (
            <>
              <div className="flex items-center gap-1">
                {FOCUS_PRESETS.map((mins) => {
                  const isCurrent = focus.durationSec === mins * 60;
                  return (
                    <button
                      key={mins}
                      type="button"
                      onClick={() => setFocusDuration(mins)}
                      className={`rounded px-1.5 py-0.5 font-mono transition-colors ${
                        isCurrent
                          ? "bg-sky-500/30 font-medium text-sky-200"
                          : "text-[var(--text-muted)] hover:bg-white/10 hover:text-[var(--text-primary)]"
                      }`}
                    >
                      {mins}m
                    </button>
                  );
                })}
              </div>
              <button
                type="button"
                onClick={() => startBreak(5)}
                className="rounded px-1.5 py-0.5 text-[var(--text-muted)] hover:bg-emerald-500/20 hover:text-emerald-300"
              >
                {t("focus.startBreak")}
              </button>
            </>
          )}
        </div>
      )}

      <div className="h-[2px] w-full bg-white/10">
        <div
          className={`h-full transition-all duration-500 ${accentBar}`}
          style={{ width: `${progress}%` }}
        />
      </div>
    </div>
  );
}
