//go:build !windows

package storage

import "os"

func atomicReplace(tmpPath, targetPath string) error {
	return os.Rename(tmpPath, targetPath)
}
