# Use Go and Wails v2 for the Windows Desktop Widget

We chose Go 1.24 + Wails v2 (WebView2 + React/TypeScript/Tailwind) over WPF (.NET), Electron, and PySide6 because the target Windows 11 host already has Go 1.24, Node 24/pnpm, and built-in WebView2 without requiring MSVC or .NET SDK setup. Pure Go (`CGO_ENABLED=0`) gives direct Win32 API control via `golang.org/x/sys/windows` while compiling to a single ~12 MB executable with ~40 MB runtime memory.

## Considered Options
- **C# / WPF (.NET 8)**: First-class WinRT Toast ergonomics, but requires installing .NET SDK and has heavier XAML styling iteration.
- **Electron**: Fast web UI iteration, but ~150 MB RAM is too heavy for a permanently resident desktop widget.
- **Python / PySide6**: Available via `uv`, but standalone packaging produces large binaries with slower cold starts.
