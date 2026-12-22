import { useEffect, useState } from "react";
import {
  ArrowDownToLine,
  BellRing,
  Check,
  Cloud,
  Copy,
  Crown,
  Download,
  ExternalLink,
  FolderOpen,
  KeyRound,
  LayoutGrid,
  Power,
  RefreshCw,
  RotateCcw,
  ShoppingBag,
  Terminal,
  Upload,
  X,
} from "lucide-react";
import { useT } from "../lib/i18n";
import { getBackend } from "../lib/wailsBridge";
import { useAppStore } from "../store/useAppStore";
import type { AnchorCorner, CollapseStyle, LanguageMode, ThemeMode } from "../types";

function formatKeyCombo(e: React.KeyboardEvent<HTMLInputElement>): string | null {
  const mods: string[] = [];
  if (e.ctrlKey) mods.push("Ctrl");
  if (e.altKey) mods.push("Alt");
  if (e.shiftKey) mods.push("Shift");
  if (e.metaKey) mods.push("Win");

  const code = e.code;
  if (
    code === "ControlLeft" ||
    code === "ControlRight" ||
    code === "AltLeft" ||
    code === "AltRight" ||
    code === "ShiftLeft" ||
    code === "ShiftRight" ||
    code === "MetaLeft" ||
    code === "MetaRight"
  ) {
    return null;
  }
  if (mods.length === 0) return null;

  let main = "";
  if (code.startsWith("Key") && code.length === 4) {
    main = code.slice(3);
  } else if (code.startsWith("Digit") && code.length === 6) {
    main = code.slice(5);
  } else if (/^F([1-9]|1\d|2[0-4])$/.test(e.key)) {
    main = e.key.toUpperCase();
  } else {
    const special: Record<string, string> = {
      Space: "Space",
      ArrowUp: "Up",
      ArrowDown: "Down",
      ArrowLeft: "Left",
      ArrowRight: "Right",
      Backquote: "`",
      Minus: "-",
      Equal: "=",
      Home: "Home",
      End: "End",
      PageUp: "PageUp",
      PageDown: "PageDown",
      Insert: "Insert",
      Delete: "Delete",
    };
    main = special[code] ?? "";
  }
  if (!main) return null;
  return [...mods, main].join("+");
}

function formatSyncTime(iso?: string): string {
  if (!iso) return "";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return d.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", second: "2-digit" });
}

export function SettingsSheet() {
  const { t, locale } = useT();
  const settings = useAppStore((s) => s.settings);
  const resolvedDataPath = useAppStore((s) => s.resolvedDataPath);
  const hotkeyStatus = useAppStore((s) => s.hotkeyStatus);
  const mcpClients = useAppStore((s) => s.mcpClients);
  const mcpSnippet = useAppStore((s) => s.mcpSnippet);
  const license = useAppStore((s) => s.license);
  const purchaseLinks = useAppStore((s) => s.purchaseLinks);
  const syncState = useAppStore((s) => s.syncState);
  const appVersion = useAppStore((s) => s.appVersion);
  const updateInfo = useAppStore((s) => s.updateInfo);

  const setSettingsOpen = useAppStore((s) => s.setSettingsOpen);
  const setOpacity = useAppStore((s) => s.setOpacity);
  const setFocusOpaque = useAppStore((s) => s.setFocusOpaque);
  const setTheme = useAppStore((s) => s.setTheme);
  const setLanguage = useAppStore((s) => s.setLanguage);
  const setCollapseStyle = useAppStore((s) => s.setCollapseStyle);
  const setAutoEdgeHide = useAppStore((s) => s.setAutoEdgeHide);
  const anchorCorner = useAppStore((s) => s.anchorCorner);
  const setAutoStart = useAppStore((s) => s.setAutoStart);
  const updateHotkeys = useAppStore((s) => s.updateHotkeys);
  const exportData = useAppStore((s) => s.exportData);
  const importData = useAppStore((s) => s.importData);
  const switchDataPath = useAppStore((s) => s.switchDataPath);
  const sendTestToast = useAppStore((s) => s.sendTestToast);
  const refreshMCPClients = useAppStore((s) => s.refreshMCPClients);
  const installMCPClient = useAppStore((s) => s.installMCPClient);
  const uninstallMCPClient = useAppStore((s) => s.uninstallMCPClient);
  const activateLicense = useAppStore((s) => s.activateLicense);
  const deactivateLicense = useAppStore((s) => s.deactivateLicense);
  const saveWebDAVConfig = useAppStore((s) => s.saveWebDAVConfig);
  const testWebDAVConnection = useAppStore((s) => s.testWebDAVConnection);
  const syncWebDAVNow = useAppStore((s) => s.syncWebDAVNow);
  const checkForUpdates = useAppStore((s) => s.checkForUpdates);
  const openLink = useAppStore((s) => s.openLink);
  const showBanner = useAppStore((s) => s.showBanner);
  const quitApp = useAppStore((s) => s.quitApp);

  const [quickAddHK, setQuickAddHK] = useState(settings.hotkeys.quickAdd);
  const [togglePinHK, setTogglePinHK] = useState(settings.hotkeys.togglePin);
  const [pendingPath, setPendingPath] = useState<{ path: string; exists: boolean } | null>(
    null,
  );
  const [copiedSnippet, setCopiedSnippet] = useState(false);

  const [licenseInput, setLicenseInput] = useState("");
  const [activating, setActivating] = useState(false);

  const [davEnabled, setDavEnabled] = useState(settings.webdav?.enabled ?? false);
  const [davEndpoint, setDavEndpoint] = useState(settings.webdav?.endpoint ?? "");
  const [davUsername, setDavUsername] = useState(settings.webdav?.username ?? "");
  const [davPassword, setDavPassword] = useState(settings.webdav?.password ?? "");
  const [davInterval, setDavInterval] = useState(settings.webdav?.intervalMinutes ?? 5);

  useEffect(() => {
    void refreshMCPClients();
  }, [refreshMCPClients]);

  useEffect(() => {
    setDavEnabled(settings.webdav?.enabled ?? false);
    setDavEndpoint(settings.webdav?.endpoint ?? "");
    setDavUsername(settings.webdav?.username ?? "");
    setDavPassword(settings.webdav?.password ?? "");
    setDavInterval(settings.webdav?.intervalMinutes ?? 5);
  }, [settings.webdav]);

  const handleActivate = async () => {
    const trimmed = licenseInput.trim();
    if (!trimmed) return;
    setActivating(true);
    const ok = await activateLicense(trimmed);
    setActivating(false);
    if (ok) setLicenseInput("");
  };

  const currentDavPayload = {
    enabled: davEnabled,
    endpoint: davEndpoint.trim(),
    username: davUsername.trim(),
    password: davPassword,
    intervalMinutes: davInterval,
  };

  const handlePickFolder = async () => {
    const api = getBackend();
    if (!api) return;
    const res = await api.PickDataFolder();
    if (!res?.path) return;
    if (res.exists) {
      setPendingPath(res);
    } else {
      await switchDataPath(res.path, false);
    }
  };

  const handleCopySnippet = async () => {
    const snippet =
      mcpSnippet ||
      JSON.stringify(
        {
          mcpServers: {
            pintodo: { command: "PinTodo.exe", args: ["--mcp"] },
          },
        },
        null,
        2,
      );
    try {
      await navigator.clipboard.writeText(snippet);
      setCopiedSnippet(true);
      showBanner(t("banner.mcpCopied"));
      window.setTimeout(() => setCopiedSnippet(false), 1800);
    } catch {
      // Clipboard may be unavailable in restricted contexts
    }
  };

  const themes: { value: ThemeMode; label: string }[] = [
    { value: "system", label: t("settings.themeSystem") },
    { value: "dark", label: t("settings.themeDark") },
    { value: "light", label: t("settings.themeLight") },
  ];

  const languages: { value: LanguageMode; label: string }[] = [
    { value: "auto", label: t("settings.langAuto") },
    { value: "zh", label: t("settings.langZh") },
    { value: "en", label: t("settings.langEn") },
  ];

  const collapseStyles: { value: CollapseStyle; label: string }[] = [
    { value: "bar", label: t("settings.collapseBar") },
    { value: "capsule", label: t("settings.collapseCapsule") },
  ];

  const anchors: { value: AnchorCorner; label: string }[] = [
    { value: "top-left", label: t("settings.anchorTopLeft") },
    { value: "top-right", label: t("settings.anchorTopRight") },
    { value: "center", label: t("settings.anchorCenter") },
    { value: "bottom-left", label: t("settings.anchorBottomLeft") },
    { value: "bottom-right", label: t("settings.anchorBottomRight") },
  ];

  const proBadge = !license.active ? (
    <span className="inline-flex items-center gap-0.5 rounded bg-amber-500/20 px-1.5 py-0.5 text-[10px] font-semibold text-amber-600 dark:text-amber-300">
      <Crown className="h-2.5 w-2.5" />
      {t("pro.badge")}
    </span>
  ) : null;

  const purchaseUrl = locale === "en" ? purchaseLinks.en || purchaseLinks.zh : purchaseLinks.zh || purchaseLinks.en;

  return (
    <div className="flex min-h-0 flex-1 flex-col bg-[rgb(var(--surface-rgb))]">
      <div className="flex shrink-0 items-center justify-between border-b border-[var(--border-subtle)] bg-[rgb(var(--surface-rgb))] px-3 py-2">
        <div className="flex items-center gap-1.5">
          <span className="text-xs font-semibold text-[var(--text-primary)]">
            {t("settings.title")}
          </span>
          {license.active && (
            <span className="inline-flex items-center gap-0.5 rounded bg-amber-500/20 px-1.5 py-0.5 text-[10px] font-semibold text-amber-600">
              <Crown className="h-2.5 w-2.5" />
              {t("pro.badge")}
            </span>
          )}
        </div>
        <button
          type="button"
          onClick={() => setSettingsOpen(false)}
          className="rounded-md p-1 text-[var(--text-secondary)] hover:bg-[var(--panel-hover)]"
        >
          <X className="h-3.5 w-3.5" />
        </button>
      </div>

      <div className="thin-scroll min-h-0 flex-1 space-y-4 overflow-y-auto bg-[rgb(var(--surface-rgb))] px-3 py-3 text-xs">
        {/* Pro License Card */}
        <section
          className={`space-y-2.5 rounded-lg border p-2.5 ${
            license.active
              ? "border-amber-500/45 bg-amber-500/10"
              : "border-[var(--border-subtle)] bg-[var(--panel-elevated)]"
          }`}
        >
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-1.5 text-xs font-semibold text-[var(--text-primary)]">
              <Crown className="h-3.5 w-3.5 text-amber-500" />
              <span>{license.active ? t("pro.activeTitle") : t("pro.freeTitle")}</span>
            </div>
            {license.active && (
              <span className="rounded bg-emerald-500/20 px-1.5 py-0.5 text-[10px] font-medium text-emerald-500">
                {license.expiresAt
                  ? new Date(license.expiresAt * 1000).toLocaleDateString()
                  : t("pro.lifetime")}
              </span>
            )}
          </div>

          {license.active ? (
            <div className="space-y-1.5">
              <div className="flex items-center justify-between text-[11px] text-[var(--text-secondary)]">
                <span className="truncate font-mono">{license.email || license.maskedKey}</span>
                {license.channel && (
                  <span className="rounded bg-[var(--panel-hover)] px-1.5 py-0.5 uppercase text-[10px]">
                    {license.channel}
                  </span>
                )}
              </div>
              <button
                type="button"
                onClick={() => void deactivateLicense()}
                className="rounded-md bg-[var(--panel-hover)] px-2 py-1 text-[11px] text-[var(--text-secondary)] hover:bg-rose-500/20 hover:text-rose-500"
              >
                {t("pro.deactivate")}
              </button>
            </div>
          ) : (
            <div className="space-y-2">
              <p className="text-[11px] leading-relaxed text-[var(--text-secondary)]">
                {t("pro.freeDesc")}
              </p>

              {purchaseUrl && (
                <button
                  type="button"
                  onClick={() => void openLink(purchaseUrl)}
                  className="flex w-full items-center justify-center gap-1.5 rounded-md bg-[var(--accent)] px-2.5 py-1.5 text-[11px] font-medium text-white hover:opacity-90"
                >
                  <ShoppingBag className="h-3.5 w-3.5" />
                  <span>{t("pro.getPro")}</span>
                  <ExternalLink className="h-3 w-3 opacity-80" />
                </button>
              )}

              <p className="text-[10px] text-[var(--text-muted)]">{t("pro.howItWorks")}</p>

              <div className="flex gap-1.5">
                <div className="flex min-w-0 flex-1 items-center gap-1.5 rounded-md border border-[var(--border-subtle)] bg-[var(--input-bg)] px-2 py-1 focus-within:border-[var(--accent)]">
                  <KeyRound className="h-3 w-3 shrink-0 text-[var(--text-muted)]" />
                  <input
                    value={licenseInput}
                    onChange={(e) => setLicenseInput(e.target.value)}
                    onKeyDown={(e) => {
                      if (e.key === "Enter") void handleActivate();
                    }}
                    placeholder={t("pro.keyPlaceholder")}
                    className="min-w-0 flex-1 bg-transparent font-mono text-[11px] text-[var(--text-primary)] outline-none placeholder:text-[var(--text-muted)]"
                  />
                </div>
                <button
                  type="button"
                  disabled={activating || !licenseInput.trim()}
                  onClick={() => void handleActivate()}
                  className="shrink-0 rounded-md bg-amber-500 px-2.5 py-1 text-[11px] font-semibold text-slate-950 hover:bg-amber-400 disabled:bg-[var(--panel-hover)] disabled:text-[var(--text-muted)]"
                >
                  {t("pro.activate")}
                </button>
              </div>
            </div>
          )}
        </section>

        {/* Theme, Language & Opacity */}
        <section className="space-y-2">
          <div className="text-[11px] font-medium text-[var(--text-secondary)]">
            {t("settings.appearance")}
          </div>
          <div className="grid grid-cols-3 gap-1 rounded-lg bg-[var(--panel-elevated)] p-1">
            {themes.map((th) => (
              <button
                key={th.value}
                type="button"
                onClick={() => void setTheme(th.value)}
                className={`rounded-md py-1 text-[11px] transition-colors ${
                  settings.theme === th.value
                    ? "bg-[var(--accent)] font-medium text-white"
                    : "text-[var(--text-secondary)] hover:text-[var(--text-primary)]"
                }`}
              >
                {th.label}
              </button>
            ))}
          </div>

          <div className="grid grid-cols-3 gap-1 rounded-lg bg-[var(--panel-elevated)] p-1">
            {languages.map((lang) => (
              <button
                key={lang.value}
                type="button"
                onClick={() => void setLanguage(lang.value)}
                className={`rounded-md py-1 text-[11px] transition-colors ${
                  (settings.language || "auto") === lang.value
                    ? "bg-[var(--accent)] font-medium text-white"
                    : "text-[var(--text-secondary)] hover:text-[var(--text-primary)]"
                }`}
              >
                {lang.label}
              </button>
            ))}
          </div>

          <div className="space-y-1">
            <div className="flex items-center justify-between text-[11px]">
              <span className="text-[var(--text-secondary)]">{t("settings.opacity")}</span>
              <span className="font-mono text-[var(--text-primary)]">
                {Math.round(settings.opacity * 100)}%
              </span>
            </div>
            <input
              type="range"
              min={25}
              max={98}
              value={Math.round(settings.opacity * 100)}
              onChange={(e) => void setOpacity(Number(e.target.value) / 100)}
              className="w-full accent-sky-400"
            />
          </div>

          <label className="flex cursor-pointer items-center justify-between rounded-lg bg-[var(--panel-elevated)] px-2.5 py-2">
            <div>
              <div>{t("settings.focusOpaque")}</div>
              <div className="text-[10px] text-[var(--text-muted)]">
                {t("settings.focusOpaqueDesc")}
              </div>
            </div>
            <input
              type="checkbox"
              checked={settings.focusOpaque}
              onChange={(e) => void setFocusOpaque(e.target.checked)}
              className="h-4 w-4 accent-sky-400"
            />
          </label>
        </section>

        {/* Window Position & Collapse Style */}
        <section className="space-y-2 border-t border-[var(--border-subtle)] pt-3">
          <div className="flex items-center gap-1.5 text-[11px] font-medium text-[var(--text-secondary)]">
            <LayoutGrid className="h-3.5 w-3.5" />
            <span>{t("settings.position")}</span>
          </div>

          <div className="grid grid-cols-5 gap-1">
            {anchors.map((a) => (
              <button
                key={a.value}
                type="button"
                onClick={() => void anchorCorner(a.value)}
                className="rounded-md bg-[var(--panel-elevated)] py-1.5 text-[11px] text-[var(--text-secondary)] transition-colors hover:bg-[var(--panel-hover)] hover:text-[var(--accent)]"
              >
                {a.label}
              </button>
            ))}
          </div>

          <div className="grid grid-cols-2 gap-1 rounded-lg bg-[var(--panel-elevated)] p-1">
            {collapseStyles.map((cs) => (
              <button
                key={cs.value}
                type="button"
                onClick={() => void setCollapseStyle(cs.value)}
                className={`rounded-md py-1 text-[11px] transition-colors ${
                  settings.collapseStyle === cs.value
                    ? "bg-[var(--accent)] font-medium text-white"
                    : "text-[var(--text-secondary)] hover:text-[var(--text-primary)]"
                }`}
              >
                {cs.label}
              </button>
            ))}
          </div>

          <label className="flex cursor-pointer items-center justify-between rounded-lg bg-[var(--panel-elevated)] px-2.5 py-2">
            <div>
              <div>{t("settings.autoEdgeHide")}</div>
              <div className="text-[10px] text-[var(--text-muted)]">
                {t("settings.autoEdgeHideDesc")}
              </div>
            </div>
            <input
              type="checkbox"
              checked={settings.autoEdgeHide}
              onChange={(e) => void setAutoEdgeHide(e.target.checked)}
              className="h-4 w-4 accent-sky-400"
            />
          </label>
        </section>

        {/* Startup & Hotkeys */}
        <section className="space-y-2 border-t border-[var(--border-subtle)] pt-3">
          <div className="text-[11px] font-medium text-[var(--text-secondary)]">
            {t("settings.hotkeys")}
          </div>

          <label className="flex cursor-pointer items-center justify-between rounded-lg bg-[var(--panel-elevated)] px-2.5 py-2">
            <span>{t("settings.autoStart")}</span>
            <input
              type="checkbox"
              checked={settings.autoStart}
              onChange={(e) => void setAutoStart(e.target.checked)}
              className="h-4 w-4 accent-sky-400"
            />
          </label>

          <div className="space-y-1.5 rounded-lg bg-[var(--panel-elevated)] p-2.5">
            <div className="flex items-center justify-between gap-2">
              <span className="text-[11px] text-[var(--text-secondary)]">
                {t("settings.hkQuickAdd")}
              </span>
              <input
                value={quickAddHK}
                readOnly
                onKeyDown={(e) => {
                  e.preventDefault();
                  if (e.key === "Backspace" || e.key === "Delete") {
                    setQuickAddHK("");
                    return;
                  }
                  const combo = formatKeyCombo(e);
                  if (combo) setQuickAddHK(combo);
                }}
                placeholder={t("settings.hkPlaceholder")}
                title={t("settings.hkTitle")}
                className="w-36 cursor-pointer rounded border border-[var(--border-subtle)] bg-transparent px-2 py-0.5 text-right font-mono text-[11px] outline-none focus:border-[var(--accent)]"
              />
            </div>
            {hotkeyStatus.quickAddErr && (
              <div className="text-[10px] text-rose-500">{hotkeyStatus.quickAddErr}</div>
            )}

            <div className="flex items-center justify-between gap-2">
              <span className="text-[11px] text-[var(--text-secondary)]">
                {t("settings.hkTogglePin")}
              </span>
              <input
                value={togglePinHK}
                readOnly
                onKeyDown={(e) => {
                  e.preventDefault();
                  if (e.key === "Backspace" || e.key === "Delete") {
                    setTogglePinHK("");
                    return;
                  }
                  const combo = formatKeyCombo(e);
                  if (combo) setTogglePinHK(combo);
                }}
                placeholder={t("settings.hkPlaceholder")}
                title={t("settings.hkTitle")}
                className="w-36 cursor-pointer rounded border border-[var(--border-subtle)] bg-transparent px-2 py-0.5 text-right font-mono text-[11px] outline-none focus:border-[var(--accent)]"
              />
            </div>
            {hotkeyStatus.togglePinErr && (
              <div className="text-[10px] text-rose-500">{hotkeyStatus.togglePinErr}</div>
            )}

            <div className="flex items-center justify-between pt-1 text-[10px] text-[var(--text-muted)]">
              <span>{t("settings.hkBuiltin")}</span>
              <button
                type="button"
                onClick={() =>
                  void updateHotkeys({
                    quickAdd: quickAddHK.trim(),
                    togglePin: togglePinHK.trim(),
                  })
                }
                className="rounded-md bg-[var(--accent)] px-2.5 py-1 text-[11px] font-medium text-white hover:opacity-90"
              >
                {t("settings.hkApply")}
              </button>
            </div>
          </div>

          <button
            type="button"
            onClick={() => void sendTestToast()}
            className="flex w-full items-center justify-center gap-1.5 rounded-lg bg-[var(--panel-elevated)] px-2.5 py-1.5 text-[11px] hover:bg-[var(--panel-hover)]"
          >
            <BellRing className="h-3.5 w-3.5 text-[var(--accent)]" />
            <span>{t("settings.testToast")}</span>
          </button>
        </section>

        {/* WebDAV BYO Cloud Sync */}
        <section className="space-y-2 border-t border-[var(--border-subtle)] pt-3">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-1.5 text-[11px] font-medium text-[var(--text-secondary)]">
              <Cloud className="h-3.5 w-3.5" />
              <span>{t("webdav.title")}</span>
            </div>
            {proBadge}
          </div>

          <p className="text-[10px] leading-relaxed text-[var(--text-muted)]">
            {t("webdav.desc")}
          </p>

          <div className="space-y-2 rounded-lg bg-[var(--panel-elevated)] p-2.5">
            <label className="flex cursor-pointer items-center justify-between">
              <span className="text-[11px]">{t("webdav.enable")}</span>
              <input
                type="checkbox"
                checked={davEnabled}
                onChange={(e) => setDavEnabled(e.target.checked)}
                className="h-4 w-4 accent-sky-400"
              />
            </label>

            <input
              value={davEndpoint}
              onChange={(e) => setDavEndpoint(e.target.value)}
              placeholder={t("webdav.endpoint")}
              className="w-full rounded border border-[var(--border-subtle)] bg-[var(--input-bg)] px-2 py-1 font-mono text-[11px] text-[var(--text-primary)] outline-none focus:border-[var(--accent)] placeholder:text-[var(--text-muted)]"
            />

            <div className="grid grid-cols-2 gap-1.5">
              <input
                value={davUsername}
                onChange={(e) => setDavUsername(e.target.value)}
                placeholder={t("webdav.username")}
                className="rounded border border-[var(--border-subtle)] bg-[var(--input-bg)] px-2 py-1 text-[11px] text-[var(--text-primary)] outline-none focus:border-[var(--accent)] placeholder:text-[var(--text-muted)]"
              />
              <input
                type="password"
                value={davPassword}
                onChange={(e) => setDavPassword(e.target.value)}
                placeholder={t("webdav.password")}
                className="rounded border border-[var(--border-subtle)] bg-[var(--input-bg)] px-2 py-1 text-[11px] text-[var(--text-primary)] outline-none focus:border-[var(--accent)] placeholder:text-[var(--text-muted)]"
              />
            </div>

            <div className="flex items-center justify-between gap-2">
              <span className="text-[11px] text-[var(--text-secondary)]">
                {t("webdav.interval")}
              </span>
              <select
                value={davInterval}
                onChange={(e) => setDavInterval(Number(e.target.value))}
                className="rounded border border-[var(--border-subtle)] bg-[var(--select-bg)] px-1.5 py-0.5 text-[11px] text-[var(--text-primary)] outline-none"
              >
                <option value={0}>{t("webdav.intervalManual")}</option>
                <option value={1}>{t("webdav.intervalMins", { n: 1 })}</option>
                <option value={5}>{t("webdav.intervalMins", { n: 5 })}</option>
                <option value={15}>{t("webdav.intervalMins", { n: 15 })}</option>
                <option value={30}>{t("webdav.intervalMins", { n: 30 })}</option>
              </select>
            </div>

            <div className="grid grid-cols-3 gap-1.5 pt-0.5">
              <button
                type="button"
                onClick={() => void testWebDAVConnection(currentDavPayload)}
                className="rounded-md bg-[var(--panel-hover)] py-1 text-[10px] hover:text-[var(--accent)]"
              >
                {t("webdav.test")}
              </button>
              <button
                type="button"
                onClick={() => void saveWebDAVConfig(currentDavPayload)}
                className="rounded-md bg-[var(--accent)] py-1 text-[10px] font-medium text-white hover:opacity-90"
              >
                {t("webdav.save")}
              </button>
              <button
                type="button"
                disabled={syncState.syncing}
                onClick={() => void syncWebDAVNow()}
                className="rounded-md bg-emerald-500/20 py-1 text-[10px] font-medium text-emerald-300 hover:bg-emerald-500/30 disabled:opacity-50"
              >
                {syncState.syncing ? t("webdav.syncing") : t("webdav.syncNow")}
              </button>
            </div>

            {syncState.lastSyncAt && (
              <div className="text-[10px] text-emerald-400/90">
                {t("webdav.lastSync", { time: formatSyncTime(syncState.lastSyncAt) })}
              </div>
            )}
            {syncState.lastError && (
              <div className="break-words text-[10px] text-rose-400">{syncState.lastError}</div>
            )}
          </div>
        </section>

        {/* Data & Backup */}
        <section className="space-y-2 border-t border-[var(--border-subtle)] pt-3">
          <div className="text-[11px] font-medium text-[var(--text-secondary)]">
            {t("settings.data")}
          </div>

          <div className="rounded-lg bg-[var(--panel-elevated)] p-2">
            <div className="text-[10px] text-[var(--text-muted)]">
              {t("settings.dataPathLabel")}
            </div>
            <div className="mt-0.5 break-all font-mono text-[10px] text-[var(--text-secondary)]">
              {resolvedDataPath || "%APPDATA%\\PinTodo\\data.json"}
            </div>
            <div className="mt-2 flex gap-1.5">
              <button
                type="button"
                onClick={() => void handlePickFolder()}
                className="flex flex-1 items-center justify-center gap-1 rounded-md bg-[var(--panel-hover)] py-1 text-[11px] hover:text-[var(--accent)]"
              >
                <FolderOpen className="h-3 w-3" />
                <span>{t("settings.changeFolder")}</span>
              </button>
              {settings.dataPath && (
                <button
                  type="button"
                  onClick={() => void switchDataPath("", true)}
                  className="flex items-center gap-1 rounded-md bg-[var(--panel-hover)] px-2 py-1 text-[11px] hover:text-[var(--accent)]"
                  title={t("settings.resetDefaultTitle")}
                >
                  <RotateCcw className="h-3 w-3" />
                  <span>{t("settings.resetDefault")}</span>
                </button>
              )}
            </div>

            {pendingPath && (
              <div className="mt-2 space-y-1.5 rounded-md border border-amber-400/35 bg-amber-500/10 p-2 text-[11px]">
                <div>{t("settings.pathConflict")}</div>
                <div className="flex gap-1.5">
                  <button
                    type="button"
                    onClick={() => {
                      const p = pendingPath.path;
                      setPendingPath(null);
                      void switchDataPath(p, true);
                    }}
                    className="flex-1 rounded bg-[var(--accent)] py-1 text-white"
                  >
                    {t("settings.loadExisting")}
                  </button>
                  <button
                    type="button"
                    onClick={() => {
                      const p = pendingPath.path;
                      setPendingPath(null);
                      void switchDataPath(p, false);
                    }}
                    className="flex-1 rounded bg-[var(--panel-hover)] py-1"
                  >
                    {t("settings.overwriteCurrent")}
                  </button>
                </div>
              </div>
            )}
          </div>

          <div className="grid grid-cols-2 gap-1.5">
            <button
              type="button"
              onClick={() => void exportData()}
              className="flex items-center justify-center gap-1 rounded-lg bg-[var(--panel-elevated)] py-1.5 text-[11px] hover:bg-[var(--panel-hover)]"
            >
              <Download className="h-3.5 w-3.5" />
              <span>{t("settings.exportJson")}</span>
            </button>
            <button
              type="button"
              onClick={() => void importData()}
              className="flex items-center justify-center gap-1 rounded-lg bg-[var(--panel-elevated)] py-1.5 text-[11px] hover:bg-[var(--panel-hover)]"
            >
              <Upload className="h-3.5 w-3.5" />
              <span>{t("settings.importJson")}</span>
            </button>
          </div>
        </section>

        {/* One-Click MCP Installer */}
        <section className="space-y-2 border-t border-[var(--border-subtle)] pt-3">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-1.5 text-[11px] font-medium text-[var(--text-secondary)]">
              <Terminal className="h-3.5 w-3.5" />
              <span>{t("settings.mcpTitle")}</span>
              {proBadge}
            </div>
            <button
              type="button"
              onClick={() => void refreshMCPClients()}
              title={t("settings.mcpRefresh")}
              className="rounded p-1 text-[var(--text-muted)] hover:bg-[var(--panel-hover)] hover:text-[var(--text-primary)]"
            >
              <RefreshCw className="h-3 w-3" />
            </button>
          </div>

          <p className="text-[10px] leading-relaxed text-[var(--text-muted)]">
            {t("settings.mcpDesc")}
          </p>

          <div className="space-y-1.5">
            {mcpClients.map((client) => (
              <div
                key={client.id}
                className="flex items-center justify-between gap-2 rounded-lg bg-[var(--panel-elevated)] px-2.5 py-2"
              >
                <div className="min-w-0 flex-1">
                  <div className="flex items-center gap-1.5">
                    <span className="truncate text-[11px] font-medium text-[var(--text-primary)]">
                      {client.name}
                    </span>
                    {client.installed ? (
                      <span
                        className={`rounded px-1.5 py-0.5 text-[9px] font-medium ${
                          client.needsUpdate
                            ? "bg-amber-500/20 text-amber-300"
                            : "bg-emerald-500/20 text-emerald-400"
                        }`}
                      >
                        {client.needsUpdate
                          ? t("settings.mcpUpdatePath")
                          : t("settings.mcpInstalled")}
                      </span>
                    ) : (
                      !client.detected && (
                        <span className="text-[9px] text-[var(--text-muted)]">
                          {t("settings.mcpNotFound")}
                        </span>
                      )
                    )}
                  </div>
                  <div
                    className="truncate font-mono text-[9px] text-[var(--text-muted)]"
                    title={client.configPath}
                  >
                    {client.configPath}
                  </div>
                </div>

                <div className="flex shrink-0 items-center gap-1">
                  {(!client.installed || client.needsUpdate) && (
                    <button
                      type="button"
                      onClick={() => void installMCPClient(client.id)}
                      className="rounded-md bg-[var(--accent)] px-2 py-1 text-[10px] font-medium text-white hover:opacity-90"
                    >
                      {client.needsUpdate
                        ? t("settings.mcpUpdatePath")
                        : t("settings.mcpInstall")}
                    </button>
                  )}
                  {client.installed && (
                    <button
                      type="button"
                      onClick={() => void uninstallMCPClient(client.id)}
                      className="rounded-md bg-[var(--panel-hover)] px-2 py-1 text-[10px] text-[var(--text-secondary)] hover:bg-rose-500/20 hover:text-rose-400"
                    >
                      {t("settings.mcpRemove")}
                    </button>
                  )}
                </div>
              </div>
            ))}
          </div>

          <button
            type="button"
            onClick={() => void handleCopySnippet()}
            className="flex w-full items-center justify-center gap-1.5 rounded-lg bg-[var(--panel-elevated)] px-2.5 py-1.5 text-[11px] text-[var(--text-secondary)] hover:bg-[var(--panel-hover)] hover:text-[var(--text-primary)]"
          >
            {copiedSnippet ? (
              <Check className="h-3.5 w-3.5 text-emerald-400" />
            ) : (
              <Copy className="h-3.5 w-3.5" />
            )}
            <span>{copiedSnippet ? t("common.copied") : t("settings.mcpCopyJson")}</span>
          </button>
        </section>

        {/* Version & Updates */}
        <section className="space-y-2 border-t border-[var(--border-subtle)] pt-3">
          <div className="text-[11px] font-medium text-[var(--text-secondary)]">
            {t("update.sectionTitle")}
          </div>
          <div className="flex items-center justify-between gap-2 rounded-lg bg-[var(--panel-elevated)] px-2.5 py-2">
            <span className="font-mono text-[11px] text-[var(--text-secondary)]">
              {t("update.currentVersion", { ver: appVersion })}
            </span>
            <div className="flex items-center gap-1.5">
              {updateInfo?.hasUpdate && (updateInfo.downloadUrl || updateInfo.releaseUrl) && (
                <button
                  type="button"
                  onClick={() =>
                    void openLink(updateInfo.downloadUrl || updateInfo.releaseUrl || "")
                  }
                  className="inline-flex items-center gap-1 rounded-md bg-sky-500/25 px-2 py-1 text-[10px] font-medium text-sky-300 hover:bg-sky-500/35"
                >
                  <ArrowDownToLine className="h-3 w-3" />
                  <span>v{updateInfo.latestVersion}</span>
                </button>
              )}
              <button
                type="button"
                onClick={() => void checkForUpdates(true)}
                className="rounded-md bg-[var(--panel-hover)] px-2 py-1 text-[10px] text-[var(--text-secondary)] hover:text-[var(--text-primary)]"
              >
                {t("update.checkNow")}
              </button>
            </div>
          </div>
        </section>
      </div>

      {/* Quit Footer */}
      <div className="border-t border-[var(--border-subtle)] px-3 py-2">
        <button
          type="button"
          onClick={() => void quitApp()}
          className="flex w-full items-center justify-center gap-1.5 rounded-lg border border-rose-500/30 bg-rose-500/10 py-1.5 text-xs text-rose-400 hover:bg-rose-500/20"
        >
          <Power className="h-3.5 w-3.5" />
          <span>{t("settings.quit")}</span>
        </button>
      </div>
    </div>
  );
}
