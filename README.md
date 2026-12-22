# PinTodo

**Windows 11 & macOS 原生质感桌面待办 + 专注胶囊 + AI 编程 Agent 桌面 HUD**  
*A lightweight, native-feeling Windows 11 & macOS desktop todo widget, edge focus capsule, and AI coding agent HUD (MCP).*

Go + Wails v2 原生轻量构建（无 Electron 内存开销），支持 **Windows 11（x64 / ARM64）** 与 **macOS（Apple Silicon + Intel 通用包）**，提供**中英双语**、**桌面贴合**与**始终置顶**一键切换、**贴边胶囊自动隐藏**、**重复任务**、**胶囊专注番茄钟**、**WebDAV 多端云同步**、**一键接入 Claude Code / Cursor / Windsurf / Claude Desktop MCP** 以及 **IDE 协议直达**。

---

## 核心特性 / Key Features

- **Win11 原生桌面贴合与毛玻璃**：
  - 桌面贴合（`Win+D` 不隐藏、不进任务栏与 `Alt+Tab`）↔ 始终置顶一键切换
  - 失焦保持 Acrylic 模糊、背景透明度滑块（文字始终 100% 清晰）、悬停/聚焦自动提亮
  - 位置锁定、一键屏幕四角/居中对齐、两种折叠形态（44px 细标题栏 / 贴边胶囊悬停滑出）
- **贴边专注番茄钟（Focus Capsule）**：
  - 支持绑定任务或自由开启专注（15m / 25m / 45m 预设、+5m、5m 休息、可静音提示音与原生 Windows 通知）
  - 窗口自动贴边隐藏后，边缘胶囊实时脉动展示剩余专注倒计时
- **完整待办与重复任务（Recurrence）**：
  - 支持每天、工作日（跳周末）、每周、每月（自动处理月末）、自定义每 N 天重复；勾选完成自动生成下一期并支持 `Ctrl+Z` 一次完整回滚
  - 自然语言时间识别（如 `30分钟后 开会`、`明天 9:30 提交周报`、`下周一 10点 评审`、`tomorrow 5pm`、`in 45m`）
  - 多行粘贴智能拆分、`Ctrl+F` 跨列表搜索、过期任务一键顺延到今天/明天
  - 交互式 Windows 通知（支持「稍后 10 分钟」「标为完成」、休眠/启动聚合补提醒）
- **AI / MCP 开发者桌面 HUD**：
  - 设置页**一键检测并写入** Claude Code、Claude Desktop、Cursor、Windsurf 的 MCP 配置（写前自动保留 `.bak` 备份）
  - 支持实时 Agent 协作态（`working` 执行中 / `needs_input` 待人工确认）与桌面 Toast 提醒、胶囊脉冲高亮
  - 关联链接支持 `http(s)://`、本地文件/目录拖入，以及开发者协议直达（`vscode://`、`cursor://`、`windsurf://`、`jetbrains://`、`obsidian://`、`notion://`）
- **中英双语 & Local-First 本地优先**：
  - 界面、托盘菜单、系统通知全面支持自动检测 / 简体中文 / English 实时切换
  - `data.json`（支持 OneDrive 等自定义同步目录、`.bak` 损坏自动回滚、导入导出）与本机 `settings.json` 分离

---

## 一键接入 Claude Code / Cursor / Windsurf（MCP）

打开 PinTodo **设置 → AI 助手一键接入（MCP）** 点击对应客户端的「一键配置」即可自动写入当前路径。  
如需手动配置：

```json
{
  "mcpServers": {
    "pintodo": {
      "command": "D:\\Apps\\PinTodo\\PinTodo.exe",
      "args": ["--mcp"]
    }
  }
}
```

可用 MCP 工具：`list_lists`、`list_tasks`（支持 `agentState` / `overdueOnly` / `query` 过滤）、`create_task`（支持 `recurrence` / `agentState` / `agentSource` / `linkTarget` / `notify`）、`update_task`、`complete_task`、`delete_task`、`add_task_link`、`add_subtask`、`toggle_subtask`、`reschedule_overdue`。

---

## 构建与下载 / Build & Release

全部功能均免费开放使用，无需激活码。

### GitHub Actions 多平台自动构建
推送 `v*` 标签或手动触发 workflow 后，会自动在 `windows-latest` 与 `macos-latest` 并行构建并发布统一 GitHub Release，包含：
- **Windows x64**：`PinTodo-windows-amd64.exe`、`PinTodo-<ver>-x64.msix`
- **Windows ARM64**：`PinTodo-windows-arm64.exe`、`PinTodo-<ver>-arm64.msix`
- **macOS Universal（Apple Silicon + Intel）**：`PinTodo-<ver>-darwin-universal.dmg`
  > 未签名的 macOS 应用首次打开若提示无法验证开发者，可右键 → 打开，或运行 `xattr -cr /Applications/PinTodo.app`。

### 本地构建

**Windows PowerShell：**
```powershell
npm --prefix frontend install
go mod tidy
.\scripts\build.ps1
# 可选：本地打包 MSIX（x64 / arm64）
.\scripts\build-msix.ps1 -Version 0.2.5 -Arch x64
```

**macOS：**
```bash
npm --prefix frontend ci && npm --prefix frontend run build
go mod tidy
bash scripts/build-macos.sh 0.2.5
```

---

## 领域模型与架构文档

- 领域术语表：[`CONTEXT.md`](./CONTEXT.md)
- 架构决策记录：
  - [`docs/adr/0001-go-wails-v2-desktop-stack.md`](./docs/adr/0001-go-wails-v2-desktop-stack.md)
  - [`docs/adr/0002-top-level-owned-desktop-pinning.md`](./docs/adr/0002-top-level-owned-desktop-pinning.md)
  - [`docs/adr/0003-protocol-ipc-toast-actions.md`](./docs/adr/0003-protocol-ipc-toast-actions.md)

## 快捷键与数据位置

- 全局快捷键：`Ctrl+Alt+N`（呼出并快速记录）、`Ctrl+Alt+P`（切换桌面贴合 / 始终置顶），均可在设置页自定义
- 窗口内快捷键：`Ctrl+F`（搜索过滤）、`Ctrl+Z`（撤销）
- `%APPDATA%\PinTodo\data.json`：待办数据（可在设置中切换至 OneDrive 等自定义目录）
- `%APPDATA%\PinTodo\settings.json`：本机窗口位置、模式、主题、语言、透明度与快捷键配置
