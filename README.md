# PinTodo

轻量级 Windows 11 桌面待办小工具：支持**桌面贴合**（嵌入桌面层且 `Win+D` 不隐藏）与**始终置顶**一键切换、多列表管理、完整待办（优先级、自然语言截止时间、Windows 原生交互式提醒、折叠备注、单层子任务、链接与本地文件关联）、位置锁定、标题栏/贴边胶囊折叠、Win11 失焦毛玻璃与悬停自动提亮、系统托盘、全局快捷键、撤销恢复、本地 MCP 接口以及双文件原子化 JSON 存储。

## 核心特性

- **双态窗口层级**：桌面贴合（`Win+D` 不隐藏、不进任务栏与 `Alt+Tab`）↔ 始终置顶一键切换
- **防误触与屏幕收纳**：位置锁定、一键屏幕四角/居中对齐、两种折叠形态（44px 细标题栏 / 贴边胶囊悬停滑出）
- **Win11 毛玻璃与对比度自适应**：失焦保持 Acrylic 模糊、背景透明度滑块（文字始终 100% 清晰）、悬停/聚焦自动提亮不透明度
- **高效录入与整理**：
  - 自然语言时间识别（如 `30分钟后 开会`、`明天 9:30 提交周报`、`下周一 10点 评审`、`tomorrow 5pm`）
  - 多行粘贴智能拆分成多条待办
  - `Ctrl+F` 跨列表关键字搜索、`Ctrl+Z` + 底部撤回条支持撤销删除/清空/完成/顺延
  - 过期任务顶部一键「顺延到今天 / 明天」
  - 拖入本地文件或粘贴网址快速关联到任务，点击一键打开
- **交互式 Windows 通知**：支持「稍后 10 分钟」「标为完成」，启动/休眠唤醒自动合并补提醒
- **本地 MCP 接口（`PinTodo.exe --mcp`）**：支持 Claude Code / Cursor 直接读写待办并实时刷新桌面窗口
- **安全本地存储**：`data.json`（支持 OneDrive 自定义目录、`.bak` 损坏自动回滚、导入导出）与 `settings.json` 分离

## 领域模型与架构文档

- 领域术语表：[`CONTEXT.md`](./CONTEXT.md)
- 架构决策记录：
  - [`docs/adr/0001-go-wails-v2-desktop-stack.md`](./docs/adr/0001-go-wails-v2-desktop-stack.md)
  - [`docs/adr/0002-top-level-owned-desktop-pinning.md`](./docs/adr/0002-top-level-owned-desktop-pinning.md)
  - [`docs/adr/0003-protocol-ipc-toast-actions.md`](./docs/adr/0003-protocol-ipc-toast-actions.md)

## 构建与下载

### GitHub Actions 自动构建

每次推送到 `main` 分支都会在 `windows-latest` 自动运行前端构建、Go 单元测试并产出 `PinTodo.exe`（可在仓库 **Actions** 页下载 Artifact）；推送 `v*` 标签会自动创建 GitHub Release 并附带 `PinTodo.exe`。

### 本地 Windows PowerShell 构建

```powershell
npm --prefix frontend install
go mod tidy
.\scripts\build.ps1
```

## 在 Claude Code / Cursor 中接入 MCP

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

可用工具：`list_lists`、`list_tasks`、`create_task`、`update_task`、`complete_task`、`delete_task`、`add_subtask`、`toggle_subtask`、`reschedule_overdue`。

## 快捷键与数据位置

- 全局快捷键：`Ctrl+Alt+N`（呼出并快速记录）、`Ctrl+Alt+P`（切换桌面贴合 / 始终置顶），均可在设置页自定义
- 窗口内快捷键：`Ctrl+F`（搜索过滤）、`Ctrl+Z`（撤销）
- `%APPDATA%\PinTodo\data.json`：待办数据（可在设置中切换至 OneDrive 等自定义目录）
- `%APPDATA%\PinTodo\settings.json`：本机窗口位置、模式、主题、透明度与快捷键配置
