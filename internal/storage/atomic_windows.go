//go:build windows

package storage

import (
	"fmt"
	"time"

	"golang.org/x/sys/windows"
)

func atomicReplace(tmpPath, targetPath string) error {
	from, err := windows.UTF16PtrFromString(tmpPath)
	if err != nil {
		return err
	}
	to, err := windows.UTF16PtrFromString(targetPath)
	if err != nil {
		return err
	}

	const flags = windows.MOVEFILE_REPLACE_EXISTING | windows.MOVEFILE_WRITE_THROUGH
	var lastErr error
	for attempt := 0; attempt < 5; attempt++ {
		if err := windows.MoveFileEx(from, to, flags); err == nil {
			return nil
		} else {
			lastErr = err
			time.Sleep(time.Duration(attempt+1) * 25 * time.Millisecond)
		}
	}
	return fmt.Errorf("atomic replace %s -> %s: %w", tmpPath, targetPath, lastErr)
}
