//go:build darwin

package darwin

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const launchAgentLabel = "com.pintodo.widget"

type AutoStarter struct{}

func NewAutoStarter() *AutoStarter {
	return &AutoStarter{}
}

func launchAgentPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Library", "LaunchAgents", launchAgentLabel+".plist"), nil
}

func (a *AutoStarter) Sync(enabled bool) error {
	return a.SetEnabled(enabled)
}

func (a *AutoStarter) SetEnabled(enabled bool) error {
	plistPath, err := launchAgentPath()
	if err != nil {
		return err
	}
	if !enabled {
		if err := os.Remove(plistPath); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}

	exePath, err := os.Executable()
	if err != nil {
		return err
	}
	if abs, err := filepath.Abs(exePath); err == nil {
		exePath = abs
	}

	if err := os.MkdirAll(filepath.Dir(plistPath), 0o755); err != nil {
		return err
	}

	var esc bytes.Buffer
	_ = xml.EscapeText(&esc, []byte(exePath))
	plist := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>%s</string>
	<key>ProgramArguments</key>
	<array>
		<string>%s</string>
	</array>
	<key>RunAtLoad</key>
	<true/>
	<key>KeepAlive</key>
	<false/>
</dict>
</plist>
`, launchAgentLabel, esc.String())

	return os.WriteFile(plistPath, []byte(plist), 0o644)
}
