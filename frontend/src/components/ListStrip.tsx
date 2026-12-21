import { useState } from "react";
import { ArrowUpDown, Check, Crown, Pencil, Plus, Trash2, X } from "lucide-react";
import { useT } from "../lib/i18n";
import { useAppStore } from "../store/useAppStore";
import type { SortMode, TaskList } from "../types";

const FREE_MAX_LISTS = 2;

interface ListStripProps {
  activeList: TaskList;
}

const SORT_ORDER: SortMode[] = ["manual", "priority", "dueTime"];

export function ListStrip({ activeList }: ListStripProps) {
  const { t } = useT();
  const lists = useAppStore((s) => s.workspace.lists);
  const license = useAppStore((s) => s.license);
  const setSettingsOpen = useAppStore((s) => s.setSettingsOpen);
  const showBanner = useAppStore((s) => s.showBanner);
  const setActiveList = useAppStore((s) => s.setActiveList);
  const createList = useAppStore((s) => s.createList);
  const renameList = useAppStore((s) => s.renameList);
  const deleteList = useAppStore((s) => s.deleteList);
  const setListSortMode = useAppStore((s) => s.setListSortMode);

  const [adding, setAdding] = useState(false);
  const [newName, setNewName] = useState("");
  const [renamingId, setRenamingId] = useState<string | null>(null);
  const [renameVal, setRenameVal] = useState("");

  const sortLabels: Record<SortMode, string> = {
    manual: t("sort.manual"),
    priority: t("sort.priority"),
    dueTime: t("sort.dueTime"),
  };

  const handleAdd = async () => {
    const trimmed = newName.trim();
    if (trimmed) {
      await createList(trimmed);
    }
    setNewName("");
    setAdding(false);
  };

  const handleRenameCommit = async () => {
    if (renamingId && renameVal.trim()) {
      await renameList(renamingId, renameVal.trim());
    }
    setRenamingId(null);
    setRenameVal("");
  };

  const cycleSort = () => {
    const idx = SORT_ORDER.indexOf(activeList.sortMode);
    const next = SORT_ORDER[(idx + 1) % SORT_ORDER.length];
    void setListSortMode(activeList.id, next);
  };

  return (
    <div className="flex shrink-0 items-center gap-1.5 border-b border-[var(--border-subtle)] px-2.5 py-1.5">
      <div className="no-scrollbar flex min-w-0 flex-1 items-center gap-1 overflow-x-auto">
        {lists.map((list) => {
          const isActive = list.id === activeList.id;
          if (renamingId === list.id) {
            return (
              <div
                key={list.id}
                className="flex shrink-0 items-center gap-1 rounded-md border border-[var(--accent)] bg-[var(--panel-elevated)] px-1.5 py-0.5"
              >
                <input
                  autoFocus
                  value={renameVal}
                  onChange={(e) => setRenameVal(e.target.value)}
                  onKeyDown={(e) => {
                    if (e.key === "Enter") void handleRenameCommit();
                    if (e.key === "Escape") setRenamingId(null);
                  }}
                  onBlur={() => void handleRenameCommit()}
                  className="w-20 bg-transparent text-xs outline-none"
                />
                <button
                  type="button"
                  onMouseDown={(e) => {
                    e.preventDefault();
                    void handleRenameCommit();
                  }}
                  className="text-emerald-400"
                >
                  <Check className="h-3 w-3" />
                </button>
              </div>
            );
          }

          return (
            <div
              key={list.id}
              className={`group flex shrink-0 items-center gap-1 rounded-md px-2 py-1 text-xs transition-colors ${
                isActive
                  ? "bg-[var(--accent-soft)] font-medium text-[var(--accent)]"
                  : "text-[var(--text-secondary)] hover:bg-[var(--panel-hover)] hover:text-[var(--text-primary)]"
              }`}
            >
              <button
                type="button"
                onClick={() => void setActiveList(list.id)}
                className="max-w-[96px] truncate text-left"
              >
                {list.name}
              </button>
              {isActive && (
                <div className="flex items-center gap-0.5 pl-0.5 opacity-70 group-hover:opacity-100">
                  <button
                    type="button"
                    onClick={() => {
                      setRenamingId(list.id);
                      setRenameVal(list.name);
                    }}
                    title={t("list.rename")}
                    className="rounded p-0.5 hover:bg-black/15"
                  >
                    <Pencil className="h-2.5 w-2.5" />
                  </button>
                  {lists.length > 1 && (
                    <button
                      type="button"
                      onClick={() => void deleteList(list.id)}
                      title={t("list.delete")}
                      className="rounded p-0.5 hover:bg-red-500/20 hover:text-red-400"
                    >
                      <Trash2 className="h-2.5 w-2.5" />
                    </button>
                  )}
                </div>
              )}
            </div>
          );
        })}

        {adding ? (
          <div className="flex shrink-0 items-center gap-1 rounded-md border border-[var(--accent)] bg-[var(--panel-elevated)] px-1.5 py-0.5">
            <input
              autoFocus
              value={newName}
              onChange={(e) => setNewName(e.target.value)}
              placeholder={t("list.placeholder")}
              onKeyDown={(e) => {
                if (e.key === "Enter") void handleAdd();
                if (e.key === "Escape") {
                  setAdding(false);
                  setNewName("");
                }
              }}
              onBlur={() => void handleAdd()}
              className="w-20 bg-transparent text-xs outline-none placeholder:text-[var(--text-muted)]"
            />
            <button
              type="button"
              onMouseDown={(e) => {
                e.preventDefault();
                setAdding(false);
                setNewName("");
              }}
              className="text-[var(--text-muted)]"
            >
              <X className="h-3 w-3" />
            </button>
          </div>
        ) : (
          <button
            type="button"
            onClick={() => {
              if (!license.active && lists.length >= FREE_MAX_LISTS) {
                showBanner(t("pro.listLimitHint"));
                setSettingsOpen(true);
                return;
              }
              setAdding(true);
            }}
            title={
              !license.active && lists.length >= FREE_MAX_LISTS
                ? t("pro.listLimitHint")
                : t("list.new")
            }
            className="flex h-6 w-6 shrink-0 items-center justify-center rounded-md text-[var(--text-secondary)] hover:bg-[var(--panel-hover)] hover:text-[var(--text-primary)]"
          >
            {!license.active && lists.length >= FREE_MAX_LISTS ? (
              <Crown className="h-3.5 w-3.5 text-amber-400" />
            ) : (
              <Plus className="h-3.5 w-3.5" />
            )}
          </button>
        )}
      </div>

      <button
        type="button"
        onClick={cycleSort}
        title={t("sort.title", { mode: sortLabels[activeList.sortMode] })}
        className="flex shrink-0 items-center gap-1 rounded-md bg-[var(--panel-elevated)] px-2 py-1 text-[11px] text-[var(--text-secondary)] transition-colors hover:bg-[var(--panel-hover)] hover:text-[var(--text-primary)]"
      >
        <ArrowUpDown className="h-3 w-3" />
        <span>{sortLabels[activeList.sortMode]}</span>
      </button>
    </div>
  );
}
