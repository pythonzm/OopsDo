package main

import (
	"embed"
	"log"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/options/windows"

	"pintodo/internal/app"
	"pintodo/internal/domain"
	"pintodo/internal/mcp"
	"pintodo/internal/platform"
	"pintodo/internal/storage"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/windows/icon.ico
var trayIconICO []byte

//go:embed build/appicon.png
var appIconPNG []byte

func main() {
	// Stdio MCP server mode: `PinTodo.exe --mcp` (no GUI / WebView2 init).
	if hasFlag(os.Args[1:], "--mcp") {
		runMCPMode()
		return
	}

	// Parse optional --toast-action <uri> flag before starting Wails/WebView2.
	cliAction, hasCLIAction := parseCLIAction(os.Args[1:])

	// Single-instance gate: if another instance is already running, forward action via Named Pipe
	// and exit in <15ms without booting WebView2.
	ipcCleanup, isPrimary := initSingleInstance(cliAction, hasCLIAction)
	if !isPrimary {
		return
	}
	defer ipcCleanup()

	application := app.New(buildPlatformDeps(trayIconICO, appIconPNG))
	if hasCLIAction {
		application.QueueIPCAction(cliAction)
	}
	startIPCListener(application)

	cfg := application.InitialSettings()
	initWidth := cfg.Bounds.Width
	initHeight := cfg.Bounds.Height
	startAsCapsule := (cfg.Collapsed && cfg.CollapseStyle == domain.CollapseStyleCapsule) ||
		(cfg.EdgeDocked && cfg.AutoEdgeHide && !cfg.Collapsed)
	if startAsCapsule {
		if cfg.DockSide == "top" {
			initWidth = 136
			initHeight = 22
		} else {
			initWidth = 24
			initHeight = 116
		}
	} else if cfg.Collapsed {
		initHeight = 44
	}

	err := wails.Run(&options.App{
		Title:             app.WindowTitle,
		Width:             initWidth,
		Height:            initHeight,
		MinWidth:          0,
		MinHeight:         0,
		Frameless:         true,
		AlwaysOnTop:       cfg.PinMode == domain.PinModeTopmost,
		DisableResize:     false,
		StartHidden:       false,
		HideWindowOnClose: false,
		BackgroundColour:  &options.RGBA{R: 0, G: 0, B: 0, A: 0},
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		DragAndDrop: &options.DragAndDrop{
			EnableFileDrop:     true,
			DisableWebViewDrop: false,
			CSSDropProperty:    "--wails-drop-target",
			CSSDropValue:       "drop",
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
		Mac: &mac.Options{
			TitleBar: &mac.TitleBar{
				TitlebarAppearsTransparent: true,
				HideTitle:                  true,
				HideTitleBar:               true,
				FullSizeContent:            true,
			},
			Appearance:           mac.DefaultAppearance,
			WebviewIsTransparent: true,
			WindowIsTranslucent:  true,
			About: &mac.AboutInfo{
				Title:   "PinTodo",
				Message: "Lightweight Desktop Todo Widget & AI Agent HUD",
				Icon:    appIconPNG,
			},
			OnUrlOpen: func(rawURL string) {
				if act, ok := platform.ParseToastURI(rawURL); ok {
					application.QueueIPCAction(act)
				}
			},
		},
	})
	if err != nil {
		log.Fatalf("wails run failed: %v", err)
	}
}

func runMCPMode() {
	appDir, err := storage.DefaultAppDataDir()
	if err != nil {
		appDir = "."
	}
	st := storage.NewStore()
	cfg, _ := st.LoadSettings(storage.ResolveSettingsPath(appDir))
	dataPath := storage.ResolveDataPath(cfg, appDir)

	srv := mcp.NewServer(dataPath, st, nil, notifyPrimaryReload)
	srv.SetAgentNotifyHandler(notifyPrimaryAgentTask)
	if err := srv.Serve(os.Stdin, os.Stdout); err != nil {
		log.Fatalf("mcp server error: %v", err)
	}
}

func hasFlag(args []string, flag string) bool {
	for _, a := range args {
		if a == flag {
			return true
		}
	}
	return false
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
