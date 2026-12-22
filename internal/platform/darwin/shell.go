//go:build darwin

package darwin

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"pintodo/internal/platform"
)

type ShellOpener struct{}

func NewShellOpener() *ShellOpener {
	return &ShellOpener{}
}

// OpenLink safely opens an allowed URI (http/https or developer deep-link schemes)
// or an existing local file/directory via macOS `open`.
func (s *ShellOpener) OpenLink(target string) error {
	trimmed := strings.TrimSpace(target)
	kind, err := platform.ValidateLinkTarget(trimmed)
	if err != nil {
		return err
	}
	if kind == platform.LinkTargetLocal {
		if _, err := os.Stat(trimmed); err != nil {
			return fmt.Errorf("file or folder not found: %s", trimmed)
		}
	}
	cmd := exec.Command("open", trimmed)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to open target: %w", err)
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
