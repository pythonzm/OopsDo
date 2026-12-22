//go:build windows

package main

import (
	"log"

	"pintodo/internal/app"
	"pintodo/internal/platform"
	"pintodo/internal/platform/win32"
)

var activeLock *win32.InstanceLock

func init() {
	win32.EnablePerMonitorV2DPI()
}

func initSingleInstance(cliAction platform.IPCAction, hasCLIAction bool) (func(), bool) {
	lock, isPrimary, err := win32.AcquireSingleInstance()
	if err != nil {
		log.Printf("main: acquire single instance failed (continuing): %v", err)
		return func() {}, true
	}
	if !isPrimary {
		act := cliAction
		if !hasCLIAction {
			act = platform.IPCAction{Action: "open"}
		}
		if err := win32.ForwardToPrimaryInstance(act); err != nil {
			log.Printf("main: forward to primary instance failed: %v", err)
		}
		return func() {}, false
	}
	activeLock = lock
	return func() { lock.Close() }, true
}

func startIPCListener(application *app.App) {
	if activeLock == nil {
		return
	}
	if err := activeLock.StartIPCServer(func(act platform.IPCAction) {
		application.QueueIPCAction(act)
	}); err != nil {
		log.Printf("main: start IPC server failed: %v", err)
	}
}

func notifyPrimaryReload() {
	_ = win32.ForwardToPrimaryInstance(platform.IPCAction{Action: "reload"})
}

func notifyPrimaryAgentTask(taskID string) {
	_ = win32.ForwardToPrimaryInstance(platform.IPCAction{Action: "agent_notify", TaskID: taskID})
}

func buildPlatformDeps(iconICO []byte, _ []byte) app.Deps {
	return app.Deps{
		Window:      win32.NewWindow(),
		Tray:        win32.NewTray(),
		Hotkeys:     win32.NewHotkeyManager(),
		AutoStarter: win32.NewAutoStarter(),
		Notifier:    win32.NewToastNotifier(),
		Shell:       win32.NewShellOpener(),
		IconICO:     iconICO,
	}
}
