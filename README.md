# PinTodo

轻量级 Windows 11 桌面待办小工具：支持**桌面贴合**（嵌入桌面层且 `Win+D` 不隐藏）与**始终置顶**一键切换、多列表管理、完整待办（优先级、截止时间、Windows 原生交互式提醒、折叠备注、单层子任务）、位置锁定、标题栏折叠、Win11 失焦毛玻璃与透明度调节、系统托盘、全局快捷键以及双文件原子化 JSON 存储。

## 领域模型与架构文档

- 领域术语表：[`CONTEXT.md`](./CONTEXT.md)
- 架构决策记录：
  - [`docs/adr/0001-go-wails-v2-desktop-stack.md`](./docs/adr/0001-go-wails-v2-desktop-stack.md)
  - [`docs/adr/0002-top-level-owned-desktop-pinning.md`](./docs/adr/0002-top-level-owned-desktop-pinning.md)
  - [`docs/adr/0003-protocol-ipc-toast-actions.md`](./docs/adr/0003-protocol-ipc-toast-actions.md)

## 构建与测试

### 1. 构建前端（WSL2 或 Windows）

```bash
npm --prefix frontend install
npm --prefix frontend run build
```

### 2. 运行 Go 单元测试并编译 `PinTodo.exe`（Windows PowerShell）

```powershell
$env:CGO_ENABLED = "0"
go mod tidy
go test -v ./internal/domain/... ./internal/storage/... ./internal/reminder/... ./internal/platform/...
New-Item -ItemType Directory -Force -Path build\bin | Out-Null
go build -tags desktop,production -ldflags "-w -s -H windowsgui" -o build\bin\PinTodo.exe .
```

或直接运行一键脚本：

```powershell
.\scripts\build.ps1
```

## 默认快捷键与数据文件

- `Ctrl+Alt+N`：呼出并聚焦快速添加输入框（可在设置中修改）
- `Ctrl+Alt+P`：切换「桌面贴合 ↔ 始终置顶」（可在设置中修改）
- `%APPDATA%\PinTodo\data.json`：待办数据（可在设置中切换至 OneDrive 等自定义目录，自动保留 `.bak` 备份）
- `%APPDATA%\PinTodo\settings.json`：本机窗口位置、模式、主题、透明度与快捷键配置
