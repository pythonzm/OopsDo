//go:build !windows && !darwin

package main

import (
	"pintodo/internal/app"
	"pintodo/internal/platform"
)

func initSingleInstance(_ platform.IPCAction, _ bool) (func(), bool) {
	return func() {}, true
}

func startIPCListener(_ *app.App) {}

func notifyPrimaryReload() {}

func notifyPrimaryAgentTask(string) {}

func buildPlatformDeps(iconICO []byte, _ []byte) app.Deps {
	return app.Deps{
		Window:      &platform.NoopWindow{},
		Tray:        platform.NoopTray{},
		Hotkeys:     platform.NoopHotkeys{},
		AutoStarter: platform.NoopAutoStarter{},
		Notifier:    platform.NoopNotifier{},
		Shell:       platform.NoopShellOpener{},
		IconICO:     iconICO,
	}
}
