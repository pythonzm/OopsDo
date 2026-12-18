import { useState } from "react";
import {
  BellRing,
  Download,
  FolderOpen,
  LayoutGrid,
  Power,
  RotateCcw,
  Terminal,
  Upload,
  X,
} from "lucide-react";
import { getBackend } from "../lib/wailsBridge";
import { useAppStore } from "../store/useAppStore";
import type { AnchorCorner, CollapseStyle, ThemeMode } from "../types";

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

export function SettingsSheet() {
  const settings = useAppStore((s) => s.settings);
  const resolvedDataPath = useAppStore((s) => s.resolvedDataPath);
  const hotkeyStatus = useAppStore((s) => s.hotkeyStatus);

  const setSettingsOpen = useAppStore((s) => s.setSettingsOpen);
  const setOpacity = useAppStore((s) => s.setOpacity);
  const setFocusOpaque = useAppStore((s) => s.setFocusOpaque);
  const setTheme = useAppStore((s) => s.setTheme);
  const setCollapseStyle = useAppStore((s) => s.setCollapseStyle);
  const setAutoEdgeHide = useAppStore((s) => s.setAutoEdgeHide);
  const anchorCorner = useAppStore((s) => s.anchorCorner);
  const setAutoStart = useAppStore((s) => s.setAutoStart);
  const updateHotkeys = useAppStore((s) => s.updateHotkeys);
  const exportData = useAppStore((s) => s.exportData);
  const importData = useAppStore((s) => s.importData);
  const switchDataPath = useAppStore((s) => s.switchDataPath);
  const sendTestToast = useAppStore((s) => s.sendTestToast);
  const quitApp = useAppStore((s) => s.quitApp);

  const [quickAddHK, setQuickAddHK] = useState(settings.hotkeys.quickAdd);
  const [togglePinHK, setTogglePinHK] = useState(settings.hotkeys.togglePin);
  const [pendingPath, setPendingPath] = useState<{ path: string; exists: boolean } | null>(
    null,
  );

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

  const themes: { value: ThemeMode; label: string }[] = [
    { value: "system", label: "跟随系统" },
    { value: "dark", label: "深色" },
    { value: "light", label: "浅色" },
  ];

  const collapseStyles: { value: CollapseStyle; label: string }[] = [
    { value: "bar", label: "顶部细标题栏" },
    { value: "capsule", label: "贴边胶囊（悬停滑出）" },
  ];

  const anchors: { value: AnchorCorner; label: string }[] = [
    { value: "top-left", label: "左上" },
    { value: "top-right", label: "右上" },
    { value: "center", label: "居中" },
    { value: "bottom-left", label: "左下" },
    { value: "bottom-right", label: "右下" },
  ];

  return (
    <div className="absolute inset-0 top-[44px] z-20 flex flex-col bg-[rgb(var(--surface-rgb))]">
      <div className="flex items-center justify-between border-b border-[var(--border-subtle)] px-3 py-2">
        <span className="text-xs font-semibold">设置</span>
        <button
          type="button"
          onClick={() => setSettingsOpen(false)}
          className="rounded-md p-1 text-[var(--text-secondary)] hover:bg-[var(--panel-hover)]"
        >
          <X className="h-3.5 w-3.5" />
        </button>
      </div>

      <div className="thin-scroll flex-1 space-y-4 overflow-y-auto px-3 py-3 text-xs">
        {/* Theme & Opacity */}
        <section className="space-y-2">
          <div className="text-[11px] font-medium text-[var(--text-secondary)]">
            外观与毛玻璃
          </div>
          <div className="grid grid-cols-3 gap-1 rounded-lg bg-[var(--panel-elevated)] p-1">
            {themes.map((t) => (
              <button
                key={t.value}
                type="button"
                onClick={() => void setTheme(t.value)}
                className={`rounded-md py-1 text-[11px] transition-colors ${
                  settings.theme === t.value
                    ? "bg-[var(--accent)] font-medium text-white"
                    : "text-[var(--text-secondary)] hover:text-[var(--text-primary)]"
                }`}
              >
                {t.label}
              </button>
            ))}
          </div>

          <div className="space-y-1">
            <div className="flex items-center justify-between text-[11px]">
              <span className="text-[var(--text-secondary)]">静置背景不透明度</span>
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
              <div>悬停/聚焦自动提亮不透明度</div>
              <div className="text-[10px] text-[var(--text-muted)]">
                操作时自动升至高对比度，移开恢复通透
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
            <span>位置对齐与折叠形态</span>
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
              <div>窗口贴边自动隐藏</div>
              <div className="text-[10px] text-[var(--text-muted)]">
                拖到屏幕左 / 右 / 顶边缘后，移开鼠标自动收成细胶囊，悬停滑出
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
            桌面与全局快捷键
          </div>

          <label className="flex cursor-pointer items-center justify-between rounded-lg bg-[var(--panel-elevated)] px-2.5 py-2">
            <span>开机自动启动</span>
            <input
              type="checkbox"
              checked={settings.autoStart}
              onChange={(e) => void setAutoStart(e.target.checked)}
              className="h-4 w-4 accent-sky-400"
            />
          </label>

          <div className="space-y-1.5 rounded-lg bg-[var(--panel-elevated)] p-2.5">
            <div className="flex items-center justify-between gap-2">
              <span className="text-[11px] text-[var(--text-secondary)]">呼出并快速记录</span>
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
                placeholder="按下组合键录制"
                title="点击后直接按下快捷键组合（Backspace 清除）"
                className="w-36 cursor-pointer rounded border border-[var(--border-subtle)] bg-transparent px-2 py-0.5 text-right font-mono text-[11px] outline-none focus:border-[var(--accent)]"
              />
            </div>
            {hotkeyStatus.quickAddErr && (
              <div className="text-[10px] text-rose-500">{hotkeyStatus.quickAddErr}</div>
            )}

            <div className="flex items-center justify-between gap-2">
              <span className="text-[11px] text-[var(--text-secondary)]">切换桌面 / 置顶</span>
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
                placeholder="按下组合键录制"
                title="点击后直接按下快捷键组合（Backspace 清除）"
                className="w-36 cursor-pointer rounded border border-[var(--border-subtle)] bg-transparent px-2 py-0.5 text-right font-mono text-[11px] outline-none focus:border-[var(--accent)]"
              />
            </div>
            {hotkeyStatus.togglePinErr && (
              <div className="text-[10px] text-rose-500">{hotkeyStatus.togglePinErr}</div>
            )}

            <div className="flex items-center justify-between pt-1 text-[10px] text-[var(--text-muted)]">
              <span>内建：Ctrl+F 搜索 · Ctrl+Z 撤销</span>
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
                应用快捷键
              </button>
            </div>
          </div>

          <button
            type="button"
            onClick={() => void sendTestToast()}
            className="flex w-full items-center justify-center gap-1.5 rounded-lg bg-[var(--panel-elevated)] px-2.5 py-1.5 text-[11px] hover:bg-[var(--panel-hover)]"
          >
            <BellRing className="h-3.5 w-3.5 text-[var(--accent)]" />
            <span>发送 Windows 测试通知</span>
          </button>
        </section>

        {/* Data & Backup */}
        <section className="space-y-2 border-t border-[var(--border-subtle)] pt-3">
          <div className="text-[11px] font-medium text-[var(--text-secondary)]">
            数据存储与备份
          </div>

          <div className="rounded-lg bg-[var(--panel-elevated)] p-2">
            <div className="text-[10px] text-[var(--text-muted)]">当前 data.json 位置</div>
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
                <span>更改目录</span>
              </button>
              {settings.dataPath && (
                <button
                  type="button"
                  onClick={() => void switchDataPath("", true)}
                  className="flex items-center gap-1 rounded-md bg-[var(--panel-hover)] px-2 py-1 text-[11px] hover:text-[var(--accent)]"
                  title="恢复默认 %APPDATA% 路径"
                >
                  <RotateCcw className="h-3 w-3" />
                  <span>默认</span>
                </button>
              )}
            </div>

            {pendingPath && (
              <div className="mt-2 space-y-1.5 rounded-md border border-amber-400/35 bg-amber-500/10 p-2 text-[11px]">
                <div>目标目录已存在 data.json，请选择：</div>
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
                    加载已有数据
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
                    用当前覆盖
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
              <span>导出 JSON</span>
            </button>
            <button
              type="button"
              onClick={() => void importData()}
              className="flex items-center justify-center gap-1 rounded-lg bg-[var(--panel-elevated)] py-1.5 text-[11px] hover:bg-[var(--panel-hover)]"
            >
              <Upload className="h-3.5 w-3.5" />
              <span>导入 JSON</span>
            </button>
          </div>
        </section>

        {/* Local MCP Hint */}
        <section className="space-y-1.5 border-t border-[var(--border-subtle)] pt-3">
          <div className="flex items-center gap-1.5 text-[11px] font-medium text-[var(--text-secondary)]">
            <Terminal className="h-3.5 w-3.5" />
            <span>AI 助手接入（MCP）</span>
          </div>
          <div className="rounded-lg bg-[var(--panel-elevated)] p-2 font-mono text-[10px] leading-relaxed text-[var(--text-secondary)]">
            PinTodo.exe --mcp
            <div className="mt-1 font-sans text-[10px] text-[var(--text-muted)]">
              支持 Claude Code / Cursor 通过标准 stdio MCP 读写待办并实时同步桌面卡片。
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
          <span>彻底退出 PinTodo</span>
        </button>
      </div>
    </div>
  );
}
