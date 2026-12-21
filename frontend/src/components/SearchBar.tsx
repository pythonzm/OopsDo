import { useEffect, useRef } from "react";
import { Search, X } from "lucide-react";
import { useT } from "../lib/i18n";
import { useAppStore } from "../store/useAppStore";

export function SearchBar() {
  const { t } = useT();
  const searchQuery = useAppStore((s) => s.searchQuery);
  const searchAllLists = useAppStore((s) => s.searchAllLists);
  const setSearchQuery = useAppStore((s) => s.setSearchQuery);
  const setSearchAllLists = useAppStore((s) => s.setSearchAllLists);
  const setSearchOpen = useAppStore((s) => s.setSearchOpen);
  const inputRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    inputRef.current?.focus();
    inputRef.current?.select();
  }, []);

  return (
    <div className="flex shrink-0 items-center gap-1.5 border-b border-[var(--border-subtle)] bg-[var(--panel-elevated)] px-2.5 py-1.5">
      <Search className="h-3.5 w-3.5 shrink-0 text-[var(--text-muted)]" />
      <input
        ref={inputRef}
        value={searchQuery}
        onChange={(e) => setSearchQuery(e.target.value)}
        onKeyDown={(e) => {
          if (e.key === "Escape") {
            setSearchOpen(false);
          }
        }}
        placeholder={t("search.placeholder")}
        className="min-w-0 flex-1 bg-transparent text-xs outline-none placeholder:text-[var(--text-muted)]"
      />
      <button
        type="button"
        onClick={() => setSearchAllLists(!searchAllLists)}
        title={searchAllLists ? t("search.allListsTitle") : t("search.currentListTitle")}
        className={`shrink-0 rounded px-1.5 py-0.5 text-[10px] transition-colors ${
          searchAllLists
            ? "bg-[var(--accent-soft)] text-[var(--accent)]"
            : "bg-[var(--panel-hover)] text-[var(--text-secondary)]"
        }`}
      >
        {searchAllLists ? t("search.allLists") : t("search.currentList")}
      </button>
      <button
        type="button"
        onClick={() => setSearchOpen(false)}
        title={t("search.closeTitle")}
        className="rounded p-0.5 text-[var(--text-muted)] hover:bg-[var(--panel-hover)] hover:text-[var(--text-primary)]"
      >
        <X className="h-3.5 w-3.5" />
      </button>
    </div>
  );
}
