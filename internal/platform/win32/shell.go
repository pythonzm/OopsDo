//go:build windows

package win32

import (
	"fmt"
	"os"
	"strings"
	"unsafe"

	"pintodo/internal/platform"
)

type ShellOpener struct{}

func NewShellOpener() *ShellOpener {
	return &ShellOpener{}
}

// OpenLink safely opens an allowed URI (http/https or developer deep-link schemes
// like vscode://, cursor://, windsurf://, jetbrains://, obsidian://, notion://)
// or an existing local file/directory via ShellExecuteW.
func (s *ShellOpener) OpenLink(target string) error {
	trimmed := strings.TrimSpace(target)
	kind, err := platform.ValidateLinkTarget(trimmed)
	if err != nil {
		return err
	}
	if kind == platform.LinkTargetLocal {
		if _, err := os.Stat(trimmed); err != nil {
			return fmt.Errorf("找不到本地文件或目录: %s", trimmed)
		}
	}

	r, _, err := procShellExecuteW.Call(
		0,
		uintptr(unsafe.Pointer(utf16Ptr("open"))),
		uintptr(unsafe.Pointer(utf16Ptr(trimmed))),
		0,
		0,
		SW_SHOWNORMAL,
	)
	if r <= 32 {
		return fmt.Errorf("打开失败 (code %d): %v", r, err)
	}
	return nil
}
