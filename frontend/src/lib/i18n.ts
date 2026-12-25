import { useAppStore } from "../store/useAppStore";
import type { LanguageMode } from "../types";

export type Locale = "zh" | "en";

const zh = {
  // Common
  "common.defaultList": "待办",
  "common.close": "关闭",
  "common.clear": "清除",
  "common.undo": "撤销",
  "common.delete": "删除",
  "common.copy": "复制",
  "common.copied": "已复制",

  // Header
  "header.pinTopmost": "始终置顶模式",
  "header.pinDesktop": "桌面贴合模式",
  "header.pinTopmostBadge": "置顶",
  "header.edgeDockedBadge": "贴边",
  "header.edgeDockedTitle": "已开启贴边自动隐藏（点击取消贴边，或直接拖离屏幕边缘）",
  "header.searchTitle": "搜索过滤 (Ctrl+F)",
  "header.focusTitle": "开启 25 分钟专注番茄钟",
  "header.focusActiveTitle": "专注计时进行中（点击停止）",
  "header.pinToggleToDesktop": "当前：始终置顶（点击切回桌面贴合）",
  "header.pinToggleToTopmost": "当前：桌面贴合（点击切换始终置顶）",
  "header.lockUnlockTitle": "位置已锁定（点击解锁拖动与缩放）",
  "header.lockTitle": "锁定位置（防止误拖缩放）",
  "header.collapseExpand": "固定展开面板",
  "header.collapseCapsule": "折叠为边缘胶囊",
  "header.collapseBar": "折叠成标题栏",
  "header.settings": "设置",
  "header.hideToTray": "隐藏到系统托盘",

  // Edge Capsule
  "capsule.title": "悬停滑出待办，点击取消贴边并展开",
  "capsule.focusTitle": "专注计时中 · 悬停滑出面板，点击取消贴边",

  // Lists & Sort
  "list.rename": "重命名列表",
  "list.delete": "删除此列表",
  "list.new": "新建列表",
  "list.placeholder": "列表名",
  "sort.manual": "手动",
  "sort.priority": "优先级",
  "sort.dueTime": "截止时间",
  "sort.title": "排序方式：{mode}（点击切换：手动拖拽 / 优先级 / 截止时间）",

  // Quick Add
  "quickAdd.placeholder": "记录待办（支持“明天9:30 开会”或多行粘贴）",
  "quickAdd.priorityTitle": "{label}（点击切换）",
  "quickAdd.scheduleTitle": "手动设置截止时间与提醒",
  "quickAdd.addTitle": "添加任务",
  "quickAdd.autoDue": "自动定时：",
  "quickAdd.autoInterval": "自动间隔提醒：",
  "quickAdd.autoTitle": "· 标题「{title}」",
  "quickAdd.ignoreNlp": "忽略时间识别，保留原文本",
  "quickAdd.in30m": "30分钟后",
  "quickAdd.today18": "今天 18:00",
  "quickAdd.tomorrow9": "明天 09:00",
  "quickAdd.remindOn": "提醒开",
  "quickAdd.remindOff": "不提醒",
  "quickAdd.remindTitle": "到点发送系统通知",
  "quickAdd.repeatLabel": "循环提醒",
  "quickAdd.repeatNone": "单次",
  "quickAdd.repeatCustom": "自定义",
  "quickAdd.repeatMinUnit": "分",

  // Priority
  "priority.label": "优先级",
  "priority.high": "高",
  "priority.medium": "中",
  "priority.low": "低",
  "priority.highFull": "高优先级",
  "priority.mediumFull": "中优先级",
  "priority.lowFull": "低优先级",

  // Search
  "search.placeholder": "搜索标题、备注、子任务或链接...",
  "search.allLists": "全部列表",
  "search.currentList": "当前列表",
  "search.allListsTitle": "当前搜索全部列表",
  "search.currentListTitle": "当前仅搜索本列表",
  "search.closeTitle": "关闭搜索 (Esc)",
  "search.noResults": "没有匹配该关键词的待办",

  // Overdue Bar
  "overdue.summary": "有 {count} 条待办已过期",
  "overdue.toToday": "顺延到今天",
  "overdue.toTomorrow": "明天",

  // Task List & Row
  "task.empty": "当前清单很清爽，在上方输入一条待办吧",
  "task.todayClear": "今日待办已清空",
  "upcoming.header": "即将到来 ({count})",
  "task.dragTitle": "拖拽排序",
  "task.completeTitle": "标为完成",
  "task.snoozed": "已延后提醒",
  "task.repeatShort": "每{minutes}分",
  "task.naggingTitle": "未完成时每 {minutes} 分钟持续提醒",
  "task.intervalTitle": "独立间隔提醒：每 {minutes} 分钟提醒一次",
  "task.openLinkTitle": "点击打开：{target}",
  "task.hasNotes": "含备注",
  "task.startFocus": "开始 25 分钟专注",
  "task.focusing": "专注中",
  "task.agentWorking": "执行中",
  "task.agentNeedsInput": "待确认",

  // Task Detail
  "detail.clearDue": "清除截止时间",
  "detail.reminder": "系统通知提醒",
  "detail.snooze10": "延后10分",
  "detail.snooze10Title": "保持原截止时间不变，10 分钟后再次提醒",
  "detail.lead0": "准点提醒",
  "detail.lead5": "提前 5 分钟",
  "detail.lead10": "提前 10 分钟",
  "detail.lead15": "提前 15 分钟",
  "detail.lead30": "提前 30 分钟",
  "detail.lead60": "提前 1 小时",
  "detail.repeatNagging": "未完成持续提醒",
  "detail.repeatInterval": "间隔提醒频率",
  "detail.repeatOnce": "仅提醒一次",
  "detail.repeatEveryMin": "每 {minutes} 分钟",
  "detail.repeatEveryHour": "每 1 小时",
  "detail.repeatCustom": "自定义分钟",
  "detail.repeatMinUnit": "分钟",
  "detail.nextRemindAt": "下次提醒 {time}",
  "detail.intervalHint": "无截止时间，按间隔持续提醒直到完成或关闭",
  "detail.recurrence": "重复周期",
  "detail.recNone": "不重复",
  "detail.recDaily": "每天",
  "detail.recWeekdays": "每个工作日",
  "detail.recWeekly": "每周",
  "detail.recMonthly": "每月",
  "detail.recInterval": "自定义天数",
  "detail.recIntervalSummary": "每 {days} 天",
  "detail.recDaysUnit": "天",
  "detail.linksHeader": "关联链接 / IDE / 本地文件（可直接拖入文件）",
  "detail.pickFile": "选择文件",
  "detail.pickFileTitle": "选择本地文件关联到此待办",
  "detail.removeLink": "移除关联",
  "detail.linkPlaceholder": "粘贴 https://、vscode:// 或本地路径，按 Enter...",
  "detail.subtasks": "子任务",
  "detail.deleteSubtask": "删除子任务",
  "detail.subtaskPlaceholder": "添加子任务，按 Enter...",
  "detail.notes": "备注",
  "detail.notesPlaceholder": "记录补充说明...",
  "detail.deleteTask": "删除任务",
  "detail.clearAgentState": "清除 AI 状态",

  // Completed Drawer
  "completed.header": "已完成 ({count})",
  "completed.clear": "清空已完成",
  "completed.restoreTitle": "点击恢复为未完成（子任务状态将完整保留）",
  "completed.deleteForever": "彻底删除",

  // Focus Bar
  "focus.work": "专注中",
  "focus.break": "休息中",
  "focus.pause": "暂停",
  "focus.resume": "继续",
  "focus.plus5": "+5分",
  "focus.completeTask": "完成任务",
  "focus.stop": "结束专注",
  "focus.startBreak": "休息 5 分",
  "focus.resumeWork": "返回专注",
  "focus.nextWork": "开始下一轮",
  "focus.savedWork": "已暂存 {time}",
  "focus.nextWorkHint": "结束后自动专注 {minutes}m",
  "focus.soundOn": "到点提示音：开（点击静音）",
  "focus.soundOff": "到点提示音：静音（点击开启）",

  // Undo Labels
  "undo.listDeleted": "删除列表「{name}」",
  "undo.batchCreated": "批量添加待办",
  "undo.taskCompleted": "完成任务",
  "undo.taskRestored": "恢复任务",
  "undo.taskDeleted": "删除任务",
  "undo.completedCleared": "清空已完成",
  "undo.rescheduleToday": "顺延过期任务到今天",
  "undo.rescheduleTomorrow": "顺延过期任务到明天",
  "undo.linkDeleted": "移除关联链接",

  // Settings
  "settings.title": "设置",
  "settings.appearance": "外观与语言",
  "settings.themeSystem": "跟随系统",
  "settings.themeDark": "深色",
  "settings.themeLight": "浅色",
  "settings.langAuto": "语言：自动",
  "settings.langZh": "简体中文",
  "settings.langEn": "English",
  "settings.opacity": "静置背景不透明度",
  "settings.focusOpaque": "悬停/聚焦自动提亮不透明度",
  "settings.focusOpaqueDesc": "操作时自动升至高对比度，移开恢复通透",
  "settings.position": "位置对齐与折叠形态",
  "settings.anchorTopLeft": "左上",
  "settings.anchorTopRight": "右上",
  "settings.anchorCenter": "居中",
  "settings.anchorBottomLeft": "左下",
  "settings.anchorBottomRight": "右下",
  "settings.collapseBar": "顶部细标题栏",
  "settings.collapseCapsule": "贴边胶囊（悬停滑出）",
  "settings.autoEdgeHide": "窗口贴边自动隐藏",
  "settings.autoEdgeHideDesc": "拖到屏幕左 / 右 / 顶边缘后，移开鼠标自动收成细胶囊，悬停滑出",
  "settings.hotkeys": "桌面与全局快捷键",
  "settings.autoStart": "开机自动启动",
  "settings.hkQuickAdd": "呼出并快速记录",
  "settings.hkTogglePin": "切换桌面 / 置顶",
  "settings.hkPlaceholder": "按下组合键录制",
  "settings.hkTitle": "点击后直接按下快捷键组合（Backspace 清除）",
  "settings.hkBuiltin": "内建：Ctrl+F 搜索 · Ctrl+Z 撤销",
  "settings.hkApply": "应用快捷键",
  "settings.testToast": "发送系统测试通知",
  "settings.data": "数据存储与备份",
  "settings.dataPathLabel": "当前 data.json 位置",
  "settings.changeFolder": "更改目录",
  "settings.resetDefault": "默认",
  "settings.resetDefaultTitle": "恢复默认应用数据目录",
  "settings.pathConflict": "目标目录已存在 data.json，请选择：",
  "settings.loadExisting": "加载已有数据",
  "settings.overwriteCurrent": "用当前覆盖",
  "settings.exportJson": "导出 JSON",
  "settings.importJson": "导入 JSON",
  "settings.mcpTitle": "AI 助手一键接入（MCP）",
  "settings.mcpDesc": "自动写入当前 OopsDo 路径到 AI 编程客户端，写前自动保留 .bak 备份。",
  "settings.mcpInstalled": "已接入",
  "settings.mcpUpdatePath": "更新路径",
  "settings.mcpInstall": "一键配置",
  "settings.mcpRemove": "移除",
  "settings.mcpNotFound": "未检测到",
  "settings.mcpCopyJson": "复制 MCP JSON 配置片段",
  "settings.mcpRefresh": "重新检测",
  "settings.mcpEmpty": "未检测到已安装的 AI 客户端（支持 Claude Code、Codex、Antigravity、Cursor、Windsurf、VS Code、Trae、Qoder、Qwen Code、CodeBuddy、Kimi Code 等）。请先启动对应工具后点右上角刷新，或复制下方配置手动接入。",
  "settings.quit": "彻底退出 OopsDo",

  // WebDAV Sync
  "webdav.title": "WebDAV 自带云同步（零服务器）",
  "webdav.desc": "支持坚果云、Nextcloud、群晖等 WebDAV，自动按时间戳双向合并冲突。",
  "webdav.enable": "启用后台自动同步",
  "webdav.endpoint": "WebDAV 地址（如 https://dav.jianguoyun.com/dav/OopsDo/）",
  "webdav.username": "用户名 / 邮箱",
  "webdav.password": "应用专用密码",
  "webdav.interval": "自动同步间隔",
  "webdav.intervalManual": "仅手动",
  "webdav.intervalMins": "每 {n} 分钟",
  "webdav.test": "测试连接",
  "webdav.save": "保存配置",
  "webdav.syncNow": "立即同步",
  "webdav.syncing": "同步中...",
  "webdav.lastSync": "上次同步：{time}",

  // Updates
  "update.sectionTitle": "版本与更新",
  "update.currentVersion": "当前版本 v{ver}",
  "update.checkNow": "检查更新",
  "update.upToDate": "已是最新版本 (v{ver})",
  "update.availableBanner": "发现新版本 v{ver}",
  "update.download": "下载更新",

  // WebDAV & Update Banners
  "banner.webdavSaved": "WebDAV 同步配置已保存",
  "banner.webdavTestOk": "连接成功：{url}",
  "banner.webdavSynced": "WebDAV 同步完成（{lists} 列表 · {tasks} 任务）",

  // Relative Dates
  "date.today": "今天",
  "date.tomorrow": "明天",
  "date.yesterday": "昨天",

  // Banners
  "banner.docked": "已贴靠屏幕{side}，移开鼠标自动隐藏",
  "banner.sideLeft": "左侧",
  "banner.sideTop": "顶部",
  "banner.sideRight": "右侧",
  "banner.undone": "已撤销：{label}",
  "banner.listDeleted": "已删除列表",
  "banner.batchCreated": "已批量添加 {count} 条待办",
  "banner.taskCompleted": "已完成 1 条待办",
  "banner.recurringCompleted": "已完成本期 · 下一期：{next}",
  "banner.taskDeleted": "已删除任务",
  "banner.completedCleared": "已清空已完成任务",
  "banner.rescheduled": "已将 {count} 条过期任务顺延到{day}",
  "banner.snoozed": "已延后 {minutes} 分钟提醒",
  "banner.linkDeleted": "已移除关联链接",
  "banner.fileAttached": "已关联本地文件",
  "banner.filesAttached": "已将 {count} 个文件关联到当前任务",
  "banner.filesCreated": "已从拖入文件创建 {count} 条待办",
  "banner.fileTaskPrefix": "处理文件：{name}",
  "banner.undocked": "已解除贴边自动隐藏",
  "banner.anchored": "已对齐到指定屏幕位置",
  "banner.autoStartFailed": "开机自启设置失败: {err}",
  "banner.hotkeysApplied": "全局快捷键已生效",
  "banner.exported": "已导出到 {path}",
  "banner.exportFailed": "导出失败: {err}",
  "banner.imported": "数据导入成功",
  "banner.dataPathUpdated": "数据存储路径已更新",
  "banner.dataPathFailed": "切换路径失败: {err}",
  "banner.testToastSent": "已发送系统测试通知",
  "banner.sendFailed": "发送失败: {err}",
  "banner.mcpInstalled": "已为 {name} 配置 OopsDo MCP（重启客户端生效）",
  "banner.mcpRemoved": "已从 {name} 移除 OopsDo MCP",
  "banner.mcpCopied": "已复制 MCP 配置 JSON",
  "banner.focusStarted": "已开始专注：{title}",
  "banner.focusFinished": "专注完成！可以休息 5 分钟",
  "banner.breakFinished": "休息结束，已自动回到专注",
  "banner.dismissWarning": "关闭提示",
} as const;

export type MessageKey = keyof typeof zh;

const en: Record<MessageKey, string> = {
  // Common
  "common.defaultList": "Tasks",
  "common.close": "Close",
  "common.clear": "Clear",
  "common.undo": "Undo",
  "common.delete": "Delete",
  "common.copy": "Copy",
  "common.copied": "Copied",

  // Header
  "header.pinTopmost": "Always on Top",
  "header.pinDesktop": "Desktop-Pinned",
  "header.pinTopmostBadge": "Top",
  "header.edgeDockedBadge": "Docked",
  "header.edgeDockedTitle": "Auto edge-hide active (click to undock, or drag away from edge)",
  "header.searchTitle": "Search (Ctrl+F)",
  "header.focusTitle": "Start 25m focus timer",
  "header.focusActiveTitle": "Focus running (click to stop)",
  "header.pinToggleToDesktop": "Always on Top (click to pin to desktop)",
  "header.pinToggleToTopmost": "Desktop-Pinned (click to float on top)",
  "header.lockUnlockTitle": "Position locked (click to unlock move/resize)",
  "header.lockTitle": "Lock position (prevent accidental drag/resize)",
  "header.collapseExpand": "Expand panel",
  "header.collapseCapsule": "Collapse to edge capsule",
  "header.collapseBar": "Collapse to title bar",
  "header.settings": "Settings",
  "header.hideToTray": "Hide to tray",

  // Edge Capsule
  "capsule.title": "Hover to peek tasks, click to undock & expand",
  "capsule.focusTitle": "Focus running · Hover to peek, click to undock",

  // Lists & Sort
  "list.rename": "Rename list",
  "list.delete": "Delete list",
  "list.new": "New list",
  "list.placeholder": "List name",
  "sort.manual": "Manual",
  "sort.priority": "Priority",
  "sort.dueTime": "Due Time",
  "sort.title": "Sort by: {mode} (click to cycle: Manual / Priority / Due Time)",

  // Quick Add
  "quickAdd.placeholder": 'Add task (e.g. "tomorrow 9:30 standup" or paste lines)',
  "quickAdd.priorityTitle": "{label} (click to cycle)",
  "quickAdd.scheduleTitle": "Set due time & reminder",
  "quickAdd.addTitle": "Add task",
  "quickAdd.autoDue": "Auto due: ",
  "quickAdd.autoInterval": "Auto interval: ",
  "quickAdd.autoTitle": '· Title "{title}"',
  "quickAdd.ignoreNlp": "Ignore detected time and keep raw text",
  "quickAdd.in30m": "In 30m",
  "quickAdd.today18": "Today 18:00",
  "quickAdd.tomorrow9": "Tomorrow 09:00",
  "quickAdd.remindOn": "Notify On",
  "quickAdd.remindOff": "Silent",
  "quickAdd.remindTitle": "Send desktop notification when due",
  "quickAdd.repeatLabel": "Repeat alert",
  "quickAdd.repeatNone": "Once",
  "quickAdd.repeatCustom": "Custom",
  "quickAdd.repeatMinUnit": "m",

  // Priority
  "priority.label": "Priority",
  "priority.high": "High",
  "priority.medium": "Med",
  "priority.low": "Low",
  "priority.highFull": "High priority",
  "priority.mediumFull": "Medium priority",
  "priority.lowFull": "Low priority",

  // Search
  "search.placeholder": "Search titles, notes, subtasks, or links...",
  "search.allLists": "All lists",
  "search.currentList": "This list",
  "search.allListsTitle": "Searching across all lists",
  "search.currentListTitle": "Searching current list only",
  "search.closeTitle": "Close search (Esc)",
  "search.noResults": "No tasks match your search",

  // Overdue Bar
  "overdue.summary": "{count} overdue task(s)",
  "overdue.toToday": "Move to Today",
  "overdue.toTomorrow": "Tomorrow",

  // Task List & Row
  "task.empty": "All clear! Type a task above to get started.",
  "task.todayClear": "All caught up for today",
  "upcoming.header": "Upcoming ({count})",
  "task.dragTitle": "Drag to reorder",
  "task.completeTitle": "Mark complete",
  "task.snoozed": "Snoozed",
  "task.repeatShort": "Every {minutes}m",
  "task.naggingTitle": "Repeats every {minutes}m until completed",
  "task.intervalTitle": "Interval reminder: every {minutes}m",
  "task.openLinkTitle": "Click to open: {target}",
  "task.hasNotes": "Has notes",
  "task.startFocus": "Start 25m focus",
  "task.focusing": "Focusing",
  "task.agentWorking": "Working",
  "task.agentNeedsInput": "Needs Input",

  // Task Detail
  "detail.clearDue": "Clear due time",
  "detail.reminder": "Desktop reminder",
  "detail.snooze10": "Snooze 10m",
  "detail.snooze10Title": "Remind again in 10 minutes without changing due time",
  "detail.lead0": "At due time",
  "detail.lead5": "5m before",
  "detail.lead10": "10m before",
  "detail.lead15": "15m before",
  "detail.lead30": "30m before",
  "detail.lead60": "1h before",
  "detail.repeatNagging": "Repeat until done",
  "detail.repeatInterval": "Alert interval",
  "detail.repeatOnce": "Once",
  "detail.repeatEveryMin": "Every {minutes}m",
  "detail.repeatEveryHour": "Every 1h",
  "detail.repeatCustom": "Custom",
  "detail.repeatMinUnit": "m",
  "detail.nextRemindAt": "Next: {time}",
  "detail.intervalHint": "No due date — alerts every interval until done or off",
  "detail.recurrence": "Repeat",
  "detail.recNone": "Does not repeat",
  "detail.recDaily": "Daily",
  "detail.recWeekdays": "Weekdays (Mon–Fri)",
  "detail.recWeekly": "Weekly",
  "detail.recMonthly": "Monthly",
  "detail.recInterval": "Every N days",
  "detail.recIntervalSummary": "Every {days} days",
  "detail.recDaysUnit": "d",
  "detail.linksHeader": "Links / IDE URIs / Local Files (drop files here)",
  "detail.pickFile": "Attach File",
  "detail.pickFileTitle": "Attach a local file to this task",
  "detail.removeLink": "Remove link",
  "detail.linkPlaceholder": "Paste https://, vscode://, or file path, press Enter...",
  "detail.subtasks": "Subtasks",
  "detail.deleteSubtask": "Delete subtask",
  "detail.subtaskPlaceholder": "Add subtask, press Enter...",
  "detail.notes": "Notes",
  "detail.notesPlaceholder": "Add details...",
  "detail.deleteTask": "Delete Task",
  "detail.clearAgentState": "Clear AI status",

  // Completed Drawer
  "completed.header": "Completed ({count})",
  "completed.clear": "Clear completed",
  "completed.restoreTitle": "Restore task (subtask states preserved)",
  "completed.deleteForever": "Delete permanently",

  // Focus Bar
  "focus.work": "Focus",
  "focus.break": "Break",
  "focus.pause": "Pause",
  "focus.resume": "Resume",
  "focus.plus5": "+5m",
  "focus.completeTask": "Complete",
  "focus.stop": "Stop focus",
  "focus.startBreak": "5m Break",
  "focus.resumeWork": "Back to Focus",
  "focus.nextWork": "Start Next Focus",
  "focus.savedWork": "Saved {time}",
  "focus.nextWorkHint": "Auto-focus {minutes}m next",
  "focus.soundOn": "Completion chime: On (click to mute)",
  "focus.soundOff": "Completion chime: Muted (click to unmute)",

  // Undo Labels
  "undo.listDeleted": 'Delete list "{name}"',
  "undo.batchCreated": "Batch add tasks",
  "undo.taskCompleted": "Complete task",
  "undo.taskRestored": "Restore task",
  "undo.taskDeleted": "Delete task",
  "undo.completedCleared": "Clear completed",
  "undo.rescheduleToday": "Move overdue to today",
  "undo.rescheduleTomorrow": "Move overdue to tomorrow",
  "undo.linkDeleted": "Remove link",

  // Settings
  "settings.title": "Settings",
  "settings.appearance": "Appearance & Language",
  "settings.themeSystem": "System",
  "settings.themeDark": "Dark",
  "settings.themeLight": "Light",
  "settings.langAuto": "Lang: Auto",
  "settings.langZh": "简体中文",
  "settings.langEn": "English",
  "settings.opacity": "Idle background opacity",
  "settings.focusOpaque": "Boost opacity on hover / focus",
  "settings.focusOpaqueDesc": "Higher contrast while interacting, translucent when idle",
  "settings.position": "Position & Collapse Style",
  "settings.anchorTopLeft": "Top-L",
  "settings.anchorTopRight": "Top-R",
  "settings.anchorCenter": "Center",
  "settings.anchorBottomLeft": "Bot-L",
  "settings.anchorBottomRight": "Bot-R",
  "settings.collapseBar": "Slim Title Bar",
  "settings.collapseCapsule": "Edge Capsule (Hover)",
  "settings.autoEdgeHide": "Auto edge-hide when docked",
  "settings.autoEdgeHideDesc": "Drag to left / right / top edge to auto-retract into a slim capsule",
  "settings.hotkeys": "Startup & Global Hotkeys",
  "settings.autoStart": "Launch at login",
  "settings.hkQuickAdd": "Quick capture",
  "settings.hkTogglePin": "Toggle Desktop / Top",
  "settings.hkPlaceholder": "Press key combo",
  "settings.hkTitle": "Click and press shortcut (Backspace to clear)",
  "settings.hkBuiltin": "Built-in: Ctrl+F Search · Ctrl+Z Undo",
  "settings.hkApply": "Apply Hotkeys",
  "settings.testToast": "Send Test Notification",
  "settings.data": "Storage & Backup",
  "settings.dataPathLabel": "Current data.json path",
  "settings.changeFolder": "Change Folder",
  "settings.resetDefault": "Default",
  "settings.resetDefaultTitle": "Reset to default app data path",
  "settings.pathConflict": "data.json already exists in target folder:",
  "settings.loadExisting": "Load existing",
  "settings.overwriteCurrent": "Overwrite with current",
  "settings.exportJson": "Export JSON",
  "settings.importJson": "Import JSON",
  "settings.mcpTitle": "AI Assistant One-Click Setup (MCP)",
  "settings.mcpDesc": "Writes current OopsDo path into AI coding clients with automatic .bak backup.",
  "settings.mcpInstalled": "Connected",
  "settings.mcpUpdatePath": "Update Path",
  "settings.mcpInstall": "Connect",
  "settings.mcpRemove": "Remove",
  "settings.mcpNotFound": "Not detected",
  "settings.mcpCopyJson": "Copy MCP JSON snippet",
  "settings.mcpRefresh": "Re-scan",
  "settings.mcpEmpty": "No installed AI clients detected (supports Claude Code, Codex, Antigravity, Cursor, Windsurf, VS Code, Trae, Qoder, Qwen Code, CodeBuddy, Kimi Code, etc.). Launch your tool once and refresh, or copy the MCP config below.",
  "settings.quit": "Quit OopsDo",

  // WebDAV Sync
  "webdav.title": "BYO Cloud Sync (WebDAV)",
  "webdav.desc": "Sync with Nextcloud, Jianguoyun, or NAS WebDAV using automatic LWW conflict merge.",
  "webdav.enable": "Enable background auto-sync",
  "webdav.endpoint": "WebDAV URL (e.g. https://cloud.example.com/remote.php/dav/files/user/OopsDo/)",
  "webdav.username": "Username",
  "webdav.password": "App password",
  "webdav.interval": "Sync interval",
  "webdav.intervalManual": "Manual only",
  "webdav.intervalMins": "Every {n}m",
  "webdav.test": "Test",
  "webdav.save": "Save",
  "webdav.syncNow": "Sync Now",
  "webdav.syncing": "Syncing...",
  "webdav.lastSync": "Last synced: {time}",

  // Updates
  "update.sectionTitle": "Version & Updates",
  "update.currentVersion": "Version v{ver}",
  "update.checkNow": "Check for Updates",
  "update.upToDate": "You're up to date (v{ver})",
  "update.availableBanner": "OopsDo v{ver} available",
  "update.download": "Download",

  // WebDAV & Update Banners
  "banner.webdavSaved": "WebDAV sync settings saved",
  "banner.webdavTestOk": "Connection OK: {url}",
  "banner.webdavSynced": "WebDAV synced ({lists} lists · {tasks} tasks)",

  // Relative Dates
  "date.today": "Today",
  "date.tomorrow": "Tomorrow",
  "date.yesterday": "Yesterday",

  // Banners
  "banner.docked": "Docked to {side} edge — moves out of the way on mouse leave",
  "banner.sideLeft": "left",
  "banner.sideTop": "top",
  "banner.sideRight": "right",
  "banner.undone": "Undone: {label}",
  "banner.listDeleted": "List deleted",
  "banner.batchCreated": "Added {count} tasks",
  "banner.taskCompleted": "Completed 1 task",
  "banner.recurringCompleted": "Completed · Next: {next}",
  "banner.taskDeleted": "Task deleted",
  "banner.completedCleared": "Cleared completed tasks",
  "banner.rescheduled": "Moved {count} overdue task(s) to {day}",
  "banner.snoozed": "Snoozed for {minutes}m",
  "banner.linkDeleted": "Link removed",
  "banner.fileAttached": "File attached",
  "banner.filesAttached": "Attached {count} file(s) to current task",
  "banner.filesCreated": "Created {count} task(s) from dropped files",
  "banner.fileTaskPrefix": "Review file: {name}",
  "banner.undocked": "Edge auto-hide disabled",
  "banner.anchored": "Window aligned",
  "banner.autoStartFailed": "Startup toggle failed: {err}",
  "banner.hotkeysApplied": "Global hotkeys updated",
  "banner.exported": "Exported to {path}",
  "banner.exportFailed": "Export failed: {err}",
  "banner.imported": "Import succeeded",
  "banner.dataPathUpdated": "Storage path updated",
  "banner.dataPathFailed": "Switch path failed: {err}",
  "banner.testToastSent": "Test notification sent",
  "banner.sendFailed": "Send failed: {err}",
  "banner.mcpInstalled": "Connected OopsDo MCP to {name} (restart client to apply)",
  "banner.mcpRemoved": "Removed OopsDo MCP from {name}",
  "banner.mcpCopied": "Copied MCP JSON config",
  "banner.focusStarted": "Focus started: {title}",
  "banner.focusFinished": "Focus block complete! Take a 5m break",
  "banner.breakFinished": "Break finished — back to focus",
  "banner.dismissWarning": "Dismiss",
};

const DICT: Record<Locale, Record<MessageKey, string>> = { zh, en };

export function resolveLocale(lang?: LanguageMode): Locale {
  if (lang === "zh" || lang === "en") return lang;
  if (typeof navigator !== "undefined" && navigator.language) {
    return navigator.language.toLowerCase().startsWith("zh") ? "zh" : "en";
  }
  return "zh";
}

export function translate(
  locale: Locale,
  key: MessageKey,
  params?: Record<string, string | number>,
): string {
  let msg = DICT[locale][key] ?? DICT.zh[key] ?? key;
  if (params) {
    for (const [k, v] of Object.entries(params)) {
      msg = msg.replaceAll(`{${k}}`, String(v));
    }
  }
  return msg;
}

export function useLocale(): Locale {
  const language = useAppStore((s) => s.settings.language);
  return resolveLocale(language);
}

export function useT() {
  const locale = useLocale();
  const t = (key: MessageKey, params?: Record<string, string | number>) =>
    translate(locale, key, params);
  return { t, locale };
}

export function formatUndoLabel(locale: Locale, raw: string): string {
  if (raw.startsWith("list_deleted:")) {
    return translate(locale, "undo.listDeleted", { name: raw.slice("list_deleted:".length) });
  }
  const map: Record<string, MessageKey> = {
    batch_created: "undo.batchCreated",
    task_completed: "undo.taskCompleted",
    task_restored: "undo.taskRestored",
    task_deleted: "undo.taskDeleted",
    completed_cleared: "undo.completedCleared",
    reschedule_today: "undo.rescheduleToday",
    reschedule_tomorrow: "undo.rescheduleTomorrow",
    link_deleted: "undo.linkDeleted",
  };
  const key = map[raw];
  return key ? translate(locale, key) : raw;
}

export function formatRecurrenceLabel(
  locale: Locale,
  rule?: { type: string; intervalDays?: number } | null,
): string {
  if (!rule || !rule.type) return "";
  switch (rule.type) {
    case "daily":
      return translate(locale, "detail.recDaily");
    case "weekdays":
      return translate(locale, "detail.recWeekdays");
    case "weekly":
      return translate(locale, "detail.recWeekly");
    case "monthly":
      return translate(locale, "detail.recMonthly");
    case "interval":
      return translate(locale, "detail.recIntervalSummary", { days: rule.intervalDays || 2 });
    default:
      return "";
  }
}
