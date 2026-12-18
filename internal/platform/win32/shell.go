//go:build windows

package win32

import (
	"fmt"
	"net/url"
	"os"
	"strings"
	"unsafe"
)

type ShellOpener struct{}

func NewShellOpener() *ShellOpener {
	return &ShellOpener{}
}

// OpenLink safely opens an http(s) URL or an existing local file/directory via ShellExecuteW.
func (s *ShellOpener) OpenLink(target string) error {
	trimmed := strings.TrimSpace(target)
	if trimmed == "" {
		return fmt.Errorf("链接目标为空")
	}

	lower := strings.ToLower(trimmed)
	isWeb := strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://")
	if isWeb {
		u, err := url.Parse(trimmed)
		if err != nil || u.Host == "" {
			return fmt.Errorf("无效的网址格式: %s", trimmed)
		}
	} else {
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
