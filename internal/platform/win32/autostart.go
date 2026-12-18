//go:build windows

package win32

import (
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows/registry"
)

const (
	runRegPath  = `Software\Microsoft\Windows\CurrentVersion\Run`
	runRegValue = "PinTodo"
)

type AutoStarter struct{}

func NewAutoStarter() *AutoStarter {
	return &AutoStarter{}
}

func (a *AutoStarter) SetEnabled(enabled bool) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runRegPath, registry.SET_VALUE|registry.QUERY_VALUE)
	if err != nil {
		return fmt.Errorf("open Run registry key: %w", err)
	}
	defer k.Close()

	if !enabled {
		err := k.DeleteValue(runRegValue)
		if err == registry.ErrNotExist {
			return nil
		}
		return err
	}

	exe, err := os.Executable()
	if err != nil {
		return err
	}
	absExe, err := filepath.Abs(exe)
	if err != nil {
		absExe = exe
	}
	return k.SetStringValue(runRegValue, fmt.Sprintf(`"%s"`, absExe))
}

func (a *AutoStarter) Sync(enabled bool) error {
	if !enabled {
		return nil
	}
	return a.SetEnabled(true)
}
