package main

import (
	"embed"
	"log"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"

	"pintodo/internal/app"
	"pintodo/internal/platform"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/windows/icon.ico
var trayIconICO []byte

func main() {
	// Parse optional --toast-action <uri> flag before starting Wails/WebView2.
	cliAction, hasCLIAction := parseCLIAction(os.Args[1:])

	// Single-instance gate: if another instance is already running, forward action via Named Pipe
	// and exit in <15ms without booting WebView2.
	ipcCleanup, isPrimary := initSingleInstance(cliAction, hasCLIAction)
	if !isPrimary {
		return
	}
	defer ipcCleanup()

	application := app.New(buildPlatformDeps(trayIconICO))
	if hasCLIAction {
		application.QueueIPCAction(cliAction)
	}
	startIPCListener(application)

	cfg := application.InitialSettings()
	initHeight := cfg.Bounds.Height
	if cfg.Collapsed {
		initHeight = 44
	}

	err := wails.Run(&options.App{
		Title:             app.WindowTitle,
		Width:             cfg.Bounds.Width,
		Height:            initHeight,
		MinWidth:          300,
		MinHeight:         44,
		Frameless:         true,
		AlwaysOnTop:       cfg.PinMode == "topmost",
		DisableResize:     false,
		StartHidden:       false,
		HideWindowOnClose: false,
		BackgroundColour:  &options.RGBA{R: 0, G: 0, B: 0, A: 0},
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		OnStartup:     application.Startup,
		OnDomReady:    application.DomReady,
		OnBeforeClose: application.BeforeClose,
		OnShutdown:    application.Shutdown,
		Bind: []any{
			application,
		},
		Windows: &windows.Options{
			WebviewIsTransparent: true,
			WindowIsTranslucent:  true,
			DisableWindowIcon:    true,
			Theme:                windows.SystemDefault,
		},
	})
	if err != nil {
		log.Fatalf("wails run failed: %v", err)
	}
}

func parseCLIAction(args []string) (platform.IPCAction, bool) {
	for i := 0; i < len(args); i++ {
		if args[i] == "--toast-action" && i+1 < len(args) {
			if act, ok := platform.ParseToastURI(args[i+1]); ok {
				return act, true
			}
		}
		if act, ok := platform.ParseToastURI(args[i]); ok {
			return act, true
		}
	}
	return platform.IPCAction{Action: "open"}, false
}
