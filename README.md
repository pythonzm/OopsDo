# PinTodo

**Windows 11 原生质感桌面待办 + 专注胶囊 + AI 编程 Agent 桌面 HUD**  
*A lightweight, native-feeling Windows 11 desktop todo widget, edge focus capsule, and AI coding agent HUD (MCP).*

单二进制 Go + Wails v2 构建（无 Electron 内存开销），支持**中英双语**、**桌面贴合**（适配 Win11 24H2/25H2，`Win+D` 不隐藏）与**始终置顶**一键切换、**贴边胶囊自动隐藏**、**重复任务**、**胶囊专注番茄钟**、**一键接入 Claude Code / Cursor / Windsurf / Claude Desktop MCP** 以及 **IDE 协议直达**。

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

## Free vs PinTodo Pro 买断授权与发卡

- **Free（免费版）**：桌面贴合/置顶、Acrylic 毛玻璃、贴边胶囊、自然语言截止时间、提醒、基础专注番茄钟、最多 2 个列表、本地 JSON 与完整导出备份。
- **PinTodo Pro（一次买断）**：无限列表、重复任务（每天/工作日/每周/每月/自定义间隔）、WebDAV 多端云同步（坚果云/Nextcloud/NAS 自动冲突合并）、一键配置 AI MCP 客户端。**任何时候移除授权都不会锁定或删除本地已有数据。**

### 离线发卡工具（`cmd/pintodo-keygen`）

```powershell
# 1. 生成 Ed25519 公私钥（私钥本地保密，公钥写入 GitHub Secret: PINTODO_LICENSE_PUBKEY）
go run ./cmd/pintodo-keygen genkey

# 2. 批量签发终身 Pro 激活码（可直接导入爱发电 / LemonSqueezy / 淘宝自动发卡）
go run ./cmd/pintodo-keygen issue -priv <PRIVATE_KEY_HEX> -channel afdian -count 10

# 3. 本地验签
go run ./cmd/pintodo-keygen verify -pub <PUBLIC_KEY_HEX> -key "PINTODO-PRO-..."
```

同时内置 LemonSqueezy 在线激活兜底（可通过构建参数 `-X pintodo/internal/license.LemonSqueezyStoreID=<ID>` 绑定商店 ID）。

---

## 构建与下载 / Build & Release

### GitHub Actions 自动构建（EXE + MSIX）
每次推送到 `main` 分支都会在 `windows-latest` 自动运行前端构建、Go 单元测试并产出 `PinTodo.exe` 与用于 Microsoft Store 上架的 `.msix` 安装包；推送 `v*` 标签会自动创建 GitHub Release 并附带产物。

可在仓库 Secrets/Variables 中配置：
- `secrets.PINTODO_LICENSE_PUBKEY`：离线 License 验签公钥（64 位 hex）
- `secrets.PINTODO_LEMONSQUEEZY_STORE_ID`：可选 LemonSqueezy 商店 ID
- `vars.PINTODO_PURCHASE_URL_ZH`：中文版「获取 Pro」按钮跳转的收款/发卡页（如爱发电商品页）
- `vars.PINTODO_PURCHASE_URL_EN`：英文版「Get PinTodo Pro」按钮跳转的收款页（如 LemonSqueezy Checkout URL）
- `vars.MSIX_IDENTITY_NAME` / `vars.MSIX_PUBLISHER` / `vars.MSIX_PUBLISHER_DISPLAY`：Microsoft Partner Center 分配的商店标识

### 本地 Windows PowerShell 构建

```powershell
npm --prefix frontend install
go mod tidy
.\scripts\build.ps1
# 可选：本地打包 MSIX
.\scripts\build-msix.ps1 -Version 0.2.0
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
