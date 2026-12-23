import { useEffect, useMemo, useRef, useState } from "react";
import { Bell, BellRing, CalendarClock, Plus, Sparkles, X } from "lucide-react";
import { useT } from "../lib/i18n";
import { parseMultiLinePaste, parseNaturalDate } from "../lib/naturalDate";
import { fromLocalDateTimeInput, toLocalDateTimeInput } from "../lib/sortTasks";
import { useAppStore } from "../store/useAppStore";
import type { Priority } from "../types";

interface QuickAddBarProps {
  listId: string;
}

const PRIORITY_CYCLE: Priority[] = ["medium", "high", "low"];
const PRIORITY_DOT: Record<Priority, string> = {
  high: "bg-rose-500",
  medium: "bg-amber-400",
  low: "bg-slate-400",
};
const REPEAT_PRESETS = [5, 10, 15, 30, 60];

export function QuickAddBar({ listId }: QuickAddBarProps) {
  const { t, locale } = useT();
  const createTask = useAppStore((s) => s.createTask);
  const batchCreateTasks = useAppStore((s) => s.batchCreateTasks);
  const focusTick = useAppStore((s) => s.quickAddFocusTick);
  const inputRef = useRef<HTMLInputElement>(null);

  const [title, setTitle] = useState("");
  const [priority, setPriority] = useState<Priority>("medium");
  const [dueLocal, setDueLocal] = useState("");
  const [remind, setRemind] = useState(true);
  const [repeatMinutes, setRepeatMinutes] = useState(0);
  const [customRepeatMode, setCustomRepeatMode] = useState(false);
  const [showSchedule, setShowSchedule] = useState(false);
  const [ignoreNlpText, setIgnoreNlpText] = useState<string | null>(null);

  useEffect(() => {
    if (focusTick > 0) {
      inputRef.current?.focus();
      inputRef.current?.select();
    }
  }, [focusTick]);

  const nlpMatch = useMemo(() => {
    if (dueLocal || repeatMinutes > 0) return null;
    const parsed = parseNaturalDate(title, new Date(), locale);
    if (!parsed) return null;
    if (ignoreNlpText === parsed.matchedText) return null;
    return parsed;
  }, [title, dueLocal, repeatMinutes, ignoreNlpText, locale]);

  const priorityLabel =
    priority === "high"
      ? t("priority.highFull")
      : priority === "medium"
        ? t("priority.mediumFull")
        : t("priority.lowFull");

  const cyclePriority = () => {
    const idx = PRIORITY_CYCLE.indexOf(priority);
    setPriority(PRIORITY_CYCLE[(idx + 1) % PRIORITY_CYCLE.length]);
  };

  const setQuickDue = (offsetMinutes?: number, preset?: "today18" | "tomorrow9") => {
    const d = new Date();
    if (offsetMinutes !== undefined) {
      d.setMinutes(d.getMinutes() + offsetMinutes);
    } else if (preset === "today18") {
      d.setHours(18, 0, 0, 0);
      if (d.getTime() <= Date.now()) d.setDate(d.getDate() + 1);
    } else if (preset === "tomorrow9") {
      d.setDate(d.getDate() + 1);
      d.setHours(9, 0, 0, 0);
    }
    setDueLocal(toLocalDateTimeInput(d.toISOString()));
    setRemind(true);
  };

  const handlePaste = async (e: React.ClipboardEvent<HTMLInputElement>) => {
    const text = e.clipboardData.getData("text/plain");
    const lines = parseMultiLinePaste(text);
    if (lines.length < 2) return;

    e.preventDefault();
    const inputs = lines.map((line) => {
      const parsed = parseNaturalDate(line, new Date(), locale);
      return {
        listId,
        title: parsed ? parsed.cleanTitle : line,
        priority,
        notes: "",
        dueAt: parsed ? parsed.dueAt : null,
        reminderEnabled: Boolean(parsed),
        leadMinutes: 0,
        repeatMinutes: parsed?.repeatMinutes ?? 0,
      };
    });
    await batchCreateTasks(inputs);
    setTitle("");
    setIgnoreNlpText(null);
  };

  const handleRepeatSelect = (raw: string) => {
    if (raw === "custom") {
      setCustomRepeatMode(true);
      const next = repeatMinutes > 0 ? repeatMinutes : 5;
      setRepeatMinutes(next);
      setRemind(true);
      return;
    }
    const mins = Number(raw) || 0;
    setCustomRepeatMode(false);
    setRepeatMinutes(mins);
    if (mins > 0) {
      setRemind(true);
    }
  };

  const submit = async () => {
    const trimmed = title.trim();
    if (!trimmed) return;

    let finalTitle = trimmed;
    let dueIso = fromLocalDateTimeInput(dueLocal);
    let finalRepeat = repeatMinutes;
    if (!dueIso && finalRepeat === 0 && nlpMatch) {
      dueIso = nlpMatch.dueAt;
      finalRepeat = nlpMatch.repeatMinutes ?? 0;
      finalTitle = nlpMatch.cleanTitle;
    }

    await createTask({
      listId,
      title: finalTitle,
      priority,
      notes: "",
      dueAt: dueIso,
      reminderEnabled: Boolean((dueIso || finalRepeat > 0) && remind),
      leadMinutes: 0,
      repeatMinutes: finalRepeat,
    });
    setTitle("");
    setDueLocal("");
    setRepeatMinutes(0);
    setCustomRepeatMode(false);
    setPriority("medium");
    setShowSchedule(false);
    setIgnoreNlpText(null);
    inputRef.current?.focus();
  };

  return (
    <div className="shrink-0 border-b border-[var(--border-subtle)] px-2.5 py-2">
      <div className="flex items-center gap-1.5 rounded-lg border border-[var(--border-subtle)] bg-[var(--panel-elevated)] px-2 py-1.5 focus-within:border-[var(--accent)]">
        <button
          type="button"
          onClick={cyclePriority}
          title={t("quickAdd.priorityTitle", { label: priorityLabel })}
          className="flex h-5 w-5 shrink-0 items-center justify-center rounded hover:bg-[var(--panel-hover)]"
        >
          <span className={`h-2.5 w-2.5 rounded-full ${PRIORITY_DOT[priority]}`} />
        </button>

        <input
          ref={inputRef}
          value={title}
          onChange={(e) => {
            setTitle(e.target.value);
            if (ignoreNlpText && !e.target.value.includes(ignoreNlpText)) {
              setIgnoreNlpText(null);
            }
          }}
          onPaste={(e) => void handlePaste(e)}
          onKeyDown={(e) => {
            if (e.key === "Enter" && !e.nativeEvent.isComposing) {
              e.preventDefault();
              void submit();
            }
          }}
          placeholder={t("quickAdd.placeholder")}
          className="min-w-0 flex-1 bg-transparent text-[13px] outline-none placeholder:text-[var(--text-muted)]"
        />

        <button
          type="button"
          onClick={() => setShowSchedule((v) => !v)}
          title={t("quickAdd.scheduleTitle")}
          className={`flex h-6 w-6 shrink-0 items-center justify-center rounded-md transition-colors ${
            dueLocal || repeatMinutes > 0 || showSchedule || nlpMatch
              ? "bg-[var(--accent-soft)] text-[var(--accent)]"
              : "text-[var(--text-secondary)] hover:bg-[var(--panel-hover)]"
          }`}
        >
          <CalendarClock className="h-3.5 w-3.5" />
        </button>

        <button
          type="button"
          onClick={() => void submit()}
          disabled={!title.trim()}
          title={t("quickAdd.addTitle")}
          className="flex h-6 w-6 shrink-0 items-center justify-center rounded-md bg-[var(--accent)] text-white transition-opacity disabled:opacity-35"
        >
          <Plus className="h-3.5 w-3.5" />
        </button>
      </div>

      {nlpMatch && (
        <div className="mt-1.5 flex items-center justify-between gap-2 rounded-md bg-[var(--accent-soft)] px-2 py-1 text-[11px] text-[var(--accent)]">
          <div className="flex min-w-0 items-center gap-1.5">
            <Sparkles className="h-3 w-3 shrink-0" />
            <span className="truncate">
              {nlpMatch.repeatMinutes ? t("quickAdd.autoInterval") : t("quickAdd.autoDue")}
              <strong>{nlpMatch.displayLabel}</strong>
              {nlpMatch.cleanTitle !== title.trim() && (
                <span className="ml-1 opacity-80">
                  {t("quickAdd.autoTitle", { title: nlpMatch.cleanTitle })}
                </span>
              )}
            </span>
          </div>
          <button
            type="button"
            onClick={() => setIgnoreNlpText(nlpMatch.matchedText)}
            title={t("quickAdd.ignoreNlp")}
            className="shrink-0 rounded p-0.5 hover:bg-black/15"
          >
            <X className="h-3 w-3" />
          </button>
        </div>
      )}

      {showSchedule && (
        <div className="mt-1.5 space-y-1.5 rounded-lg bg-[var(--panel-elevated)] px-2 py-1.5 text-[11px]">
          <div className="flex flex-wrap items-center gap-1.5">
            <button
              type="button"
              onClick={() => setQuickDue(30)}
              className="rounded bg-[var(--panel-hover)] px-1.5 py-0.5 hover:text-[var(--accent)]"
            >
              {t("quickAdd.in30m")}
            </button>
            <button
              type="button"
              onClick={() => setQuickDue(undefined, "today18")}
              className="rounded bg-[var(--panel-hover)] px-1.5 py-0.5 hover:text-[var(--accent)]"
            >
              {t("quickAdd.today18")}
            </button>
            <button
              type="button"
              onClick={() => setQuickDue(undefined, "tomorrow9")}
              className="rounded bg-[var(--panel-hover)] px-1.5 py-0.5 hover:text-[var(--accent)]"
            >
              {t("quickAdd.tomorrow9")}
            </button>
            <input
              type="datetime-local"
              value={dueLocal}
              onChange={(e) => setDueLocal(e.target.value)}
              className="min-w-[140px] flex-1 rounded border border-[var(--border-subtle)] bg-transparent px-1.5 py-0.5 text-[11px] outline-none"
            />
          </div>
          <div className="flex flex-wrap items-center justify-between gap-1.5">
            <div className="flex items-center gap-1">
              <BellRing className="h-3 w-3 text-[var(--text-secondary)]" />
              <span className="text-[10px] text-[var(--text-secondary)]">
                {t("quickAdd.repeatLabel")}
              </span>
              <select
                value={
                  customRepeatMode || (repeatMinutes > 0 && !REPEAT_PRESETS.includes(repeatMinutes))
                    ? "custom"
                    : String(repeatMinutes)
                }
                onChange={(e) => handleRepeatSelect(e.target.value)}
                className="rounded border border-[var(--border-subtle)] bg-[var(--select-bg)] px-1.5 py-0.5 text-[11px] text-[var(--text-primary)] outline-none"
              >
                <option value="0">{t("quickAdd.repeatNone")}</option>
                {REPEAT_PRESETS.map((m) => (
                  <option key={m} value={String(m)}>
                    {m === 60 ? t("detail.repeatEveryHour") : t("detail.repeatEveryMin", { minutes: m })}
                  </option>
                ))}
                <option value="custom">{t("quickAdd.repeatCustom")}</option>
              </select>
              {(customRepeatMode ||
                (repeatMinutes > 0 && !REPEAT_PRESETS.includes(repeatMinutes))) && (
                <div className="flex items-center gap-0.5">
                  <input
                    type="number"
                    min={1}
                    max={1440}
                    value={repeatMinutes || 5}
                    onChange={(e) => {
                      const v = Math.max(1, Math.min(1440, Math.round(Number(e.target.value) || 1)));
                      setRepeatMinutes(v);
                      setRemind(true);
                    }}
                    className="w-12 rounded border border-[var(--border-subtle)] bg-transparent px-1 py-0.5 text-center font-mono text-[11px] outline-none focus:border-[var(--accent)]"
                  />
                  <span className="text-[10px] text-[var(--text-muted)]">
                    {t("quickAdd.repeatMinUnit")}
                  </span>
                </div>
              )}
            </div>
            <div className="flex items-center gap-1.5">
              <button
                type="button"
                onClick={() => setRemind((r) => !r)}
                className={`flex items-center gap-1 rounded px-1.5 py-0.5 ${
                  remind ? "bg-[var(--accent-soft)] text-[var(--accent)]" : "text-[var(--text-muted)]"
                }`}
                title={t("quickAdd.remindTitle")}
              >
                <Bell className="h-3 w-3" />
                <span>{remind ? t("quickAdd.remindOn") : t("quickAdd.remindOff")}</span>
              </button>
              {(dueLocal || repeatMinutes > 0) && (
                <button
                  type="button"
                  onClick={() => {
                    setDueLocal("");
                    setRepeatMinutes(0);
                    setCustomRepeatMode(false);
                  }}
                  className="text-[var(--text-muted)] hover:text-rose-400"
                >
                  {t("common.clear")}
                </button>
              )}
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
