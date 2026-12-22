//go:build darwin

package main

import (
	"log"

	"pintodo/internal/app"
	"pintodo/internal/platform"
	"pintodo/internal/platform/darwin"
)

var activeLock *darwin.InstanceLock

func initSingleInstance(cliAction platform.IPCAction, hasCLIAction bool) (func(), bool) {
	lock, isPrimary, err := darwin.AcquireSingleInstance()
	if err != nil {
		log.Printf("main: acquire single instance failed (continuing): %v", err)
		return func() {}, true
	}
	if !isPrimary {
		act := cliAction
		if !hasCLIAction {
			act = platform.IPCAction{Action: "open"}
		}
		if err := darwin.ForwardToPrimaryInstance(act); err != nil {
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
	_ = darwin.ForwardToPrimaryInstance(platform.IPCAction{Action: "reload"})
}

func notifyPrimaryAgentTask(taskID string) {
	_ = darwin.ForwardToPrimaryInstance(platform.IPCAction{Action: "agent_notify", TaskID: taskID})
}

func buildPlatformDeps(_ []byte, iconPNG []byte) app.Deps {
	return app.Deps{
		Window:      darwin.NewWindow(),
		Tray:        darwin.NewTray(),
		Hotkeys:     darwin.NewHotkeyManager(),
		AutoStarter: darwin.NewAutoStarter(),
		Notifier:    darwin.NewNotifier(),
		Shell:       darwin.NewShellOpener(),
		IconICO:     iconPNG,
	}
}
