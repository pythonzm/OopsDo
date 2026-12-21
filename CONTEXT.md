# PinTodo

A lightweight Windows desktop todo widget that anchors to a chosen screen region, toggles between staying on the desktop surface and floating above all windows, and manages prioritized tasks with reminders.

## Language

**Widget**:
The single desktop-anchored window that renders the active List and owns screen placement, size, Pin Mode, Position Lock, Collapse state, and visual appearance.
_Avoid_: Panel, sticky note, board, frame

**Pin Mode**:
The Widget's Z-order attachment mode: either *Desktop-Pinned* or *Always-on-Top*.
_Avoid_: Topmost flag, window layer, sticky mode

**Desktop-Pinned**:
A Pin Mode where the Widget sits directly on the Windows desktop surface beneath all regular application windows and remains visible after `Win+D` (Show Desktop).
_Avoid_: Background mode, wallpaper mode, normal window

**Always-on-Top**:
A Pin Mode where the Widget floats above all regular application windows.
_Avoid_: Foreground, floating, topmost

**Position Lock**:
A Widget state that prevents accidental moving or resizing while keeping all List and Task interactions enabled.
_Avoid_: Frozen mode, read-only mode, click-through

**List**:
A named, ordered collection of Tasks displayed inside the Widget; at least one List always exists and one List is active at a time.
_Avoid_: Category, group, folder, tab

**Sort Mode**:
The per-List ordering strategy for active Tasks: `Manual` (drag-and-drop enabled), `Priority`, or `DueTime`.
_Avoid_: Filter, view mode

**Task**:
An actionable item belonging to one List, carrying a title, completion state, Priority, optional plain-text notes, optional Subtasks, optional Task Links, and an optional Due Time with a one-off Reminder.
_Avoid_: Todo, item, entry, card

**Task Link**:
An attached `http`/`https` URL, allowlisted developer deep link (`vscode://`, `cursor://`, `windsurf://`, `jetbrains://`, `obsidian://`, `notion://`), or local file/folder path linked to a Task for one-click opening via the Windows Shell.
_Avoid_: Attachment, shortcut, bookmark

**Recurrence**:
An optional repeating schedule (`daily`, `weekdays`, `weekly`, `monthly`, or custom `interval` days) on a Task; completing a recurring Task atomically spawns its next occurrence within the same Undo entry.
_Avoid_: Repeat job, cron, template

**Focus Session**:
A drift-free Pomodoro countdown (work or break) optionally bound to a Task, displayed in the Focus Bar and live inside the retracted Edge Capsule, firing a Windows Toast and optional chime on completion.
_Avoid_: Stopwatch, alarm clock

**Agent State**:
An optional live collaboration status (`working` or `needs_input`) and `AgentSource` set on a Task by an AI coding assistant via MCP; `needs_input` surfaces a desktop Toast notification and highlights the Task and Edge Capsule.
_Avoid_: Bot flag, AI tag

**Edge Capsule**:
A collapsed Widget presentation that docks flush to the nearest left or right screen edge as a slim vertical pill and slides open an interactive preview on pointer hover.
_Avoid_: Pill bar, mini orb, docked drawer

**Subtask**:
A single-level checklist step nested inside a Task; its checked state is preserved independently when the parent Task is completed or restored.
_Avoid_: Child task, sub-todo, step

**Priority**:
The urgency tier of a Task: `High`, `Medium`, or `Low`.
_Avoid_: Importance, level, star

**Reminder**:
A one-off scheduled Windows notification tied to an incomplete Task, firing at `remindAt` (at or before Due Time), supporting *Snooze* (postponing `remindAt` by 10 minutes without changing Due Time) and *Mark Complete*, plus a single aggregated missed-reminder catch-up on launch or wake.
_Avoid_: Alarm, alert, popup

**Workspace Data**:
The portable collection of Lists, Tasks, Subtasks, and Reminder states stored independently from machine-local preferences.
_Avoid_: App state, user config

**Device Preferences**:
Machine-local Widget settings (window bounds, Pin Mode, Position Lock, Collapse state, opacity, theme, hotkeys, launch-on-startup, and Workspace Data file path).
_Avoid_: App data, profile
