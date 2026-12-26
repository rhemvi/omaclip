// Package main is the entry point for the omaclip desktop application.
package main

import (
	"embed"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/rhemvi/omaclip/app"
	"github.com/rhemvi/omaclip/business/theme"
	"github.com/rhemvi/omaclip/business/tray"
	"github.com/rhemvi/omaclip/business/window"
	"github.com/rhemvi/omaclip/foundation/logger"
	"github.com/rhemvi/omaclip/foundation/vcs"

	"github.com/ardanlabs/conf/v3"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var appIcon []byte

//go:embed build/trayicon.png
var trayMask []byte

//go:embed build/omaclip.svg.tpl
var papercraftIcon []byte

const appName = "Omaclip"
const appID = "omaclip"
const appVersion = "0.11.0"

type appConfig struct {
	Show                   bool   `conf:"default:false,help:show and focus the window"`
	Hide                   bool   `conf:"default:false,help:hide the window if Omaclip is running"`
	Toggle                 bool   `conf:"default:false,help:toggle window visibility"`
	SetupThemedIconOmarchy bool   `conf:"help:prompt to install the Omarchy Papercraft launcher icon and exit"`
	ThemeColorPath         string `conf:"help:full path to an Omarchy theme colors.toml file; when unset Omarchy 4 and 3 locations are detected automatically"`
	ConfigPath             string `conf:"help:path to the omaclip config file (default: $HOME/.config/omaclip/config.json)"`
	CopyHook               string `conf:"help:shell command to run after copying an item from history"`
	Debug                  bool   `conf:"default:false,help:enable debug log level"`
	Tray                   struct {
		Enable      bool `conf:"default:false,help:enable the system tray and hide the window on close"`
		StartHidden bool `conf:"default:false,help:start with the window hidden when the system tray is enabled"`
	}
	Clipboard struct {
		MaxHistory       int           `conf:"default:50,help:maximum number of clipboard entries to keep in history"`
		MaxPinned        int           `conf:"default:3,help:maximum number of clipboard items that can be pinned at the top of the list"`
		MaxPngImageMB    int           `conf:"default:5,help:maximum PNG image size in megabytes to accept into clipboard history"`
		MaxNonPngImageMB int           `conf:"default:2,help:maximum non-PNG image size in megabytes to accept into clipboard history (e.g. JPEG from file managers or macOS clipboard)"`
		PollInterval     time.Duration `conf:"default:2s,help:in case we fallback to polling how often to poll the system clipboard"`
	}
	RemoteClipboards struct {
		MaxHistory   int           `conf:"default:5,help:maximum number of local clipboard entries to transmit to remote peers"`
		PollInterval time.Duration `conf:"default:2s,help:how often to fetch clipboard entries from remote peers"`
		Disable      bool          `conf:"default:false,help:disable fetching clipboards from remote peers"`
	}
	Peers struct {
		PollInterval  time.Duration `conf:"default:2s,help:how often to browse for peers on the local network via mDNS"`
		MDNSInterface string        `conf:"help:bind mDNS to a specific network interface (e.g. wlan0) instead of all interfaces"`
		List          []string      `conf:"help:manually specify peers [name@]ip:port (e.g. dell@192.168.1.53:36742 or 192.168.1.53:36742) will disable mDNS peer discovery if set"`
	}
	SyncServer struct {
		Port int `conf:"default:0,help:port the clipboard sync HTTPS server will listen on; zero uses an OS-assigned port"`
	}
	conf.Version
}

func (cfg appConfig) windowAction() (window.Action, error) {
	switch {
	case cfg.Show && cfg.Hide, cfg.Show && cfg.Toggle, cfg.Hide && cfg.Toggle:
		return "", errors.New("--show, --hide and --toggle are mutually exclusive")
	case cfg.Hide:
		return window.Hide, nil
	case cfg.Toggle:
		return window.Toggle, nil
	default:
		return window.Show, nil
	}
}

func (cfg appConfig) startHidden() bool {
	return cfg.Tray.StartHidden && !cfg.Show && !cfg.Toggle
}

type mainWindow struct{ *application.WebviewWindow }

// GTK cannot query the minimised state until the initially hidden window is realised.
func (w mainWindow) State() (visible, minimised bool) {
	visible = w.IsVisible()
	if runtime.GOOS == "linux" && !visible {
		return false, false
	}
	return visible, w.IsMinimised()
}

func (w mainWindow) Show() { w.WebviewWindow.Show() }
func (w mainWindow) Hide() { w.WebviewWindow.Hide() }

func main() {
	if err := run(); err != nil {
		logger.New(slog.LevelInfo).Error("application error", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg := appConfig{
		ConfigPath: filepath.Join(os.Getenv("HOME"), ".config/omaclip/config.json"),
	}
	cfg.Build = vcs.Version(appVersion)

	help, err := conf.Parse("OMACLIP", &cfg)
	if errors.Is(err, conf.ErrHelpWanted) || errors.Is(err, conf.ErrVersionWanted) {
		fmt.Println(help)
		return nil
	}
	if err != nil {
		return fmt.Errorf("parsing config: %w", err)
	}

	action, err := cfg.windowAction()
	if err != nil {
		return err
	}

	if cfg.SetupThemedIconOmarchy {
		return theme.SetupThemedIconOmarchy(appName, papercraftIcon)
	}

	minLevel := slog.LevelInfo
	if cfg.Debug {
		minLevel = slog.LevelDebug
	}
	log := logger.New(minLevel)

	controller := window.New(application.InvokeAsync)
	wailsApp := application.New(application.Options{
		Name:        appID,
		Description: "A clipboard manager with local network sync",
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID:       "com.rhemvi.omaclip",
			ExitCode:       0,
			AdditionalData: map[string]string{"action": string(action)},
			OnSecondInstanceLaunch: func(data application.SecondInstanceData) {
				controller.Dispatch(window.Action(data.AdditionalData["action"]))
			},
		},
	})

	if action == window.Hide {
		return nil
	}

	cfgStr, err := conf.String(&cfg)
	if err != nil {
		return fmt.Errorf("building config string: %w", err)
	}
	log.Info("application configuration", "config", cfgStr)

	trayEnabled, startHidden := tray.Resolve(cfg.Tray.Enable, cfg.startHidden())
	if cfg.Tray.Enable && !trayEnabled {
		log.Warn("system tray unavailable, using normal window behavior")
	}

	service := app.NewApp(wailsApp, log, app.Config{
		MaxHistory:                   cfg.Clipboard.MaxHistory,
		MaxPinned:                    cfg.Clipboard.MaxPinned,
		MaxPngImageMB:                cfg.Clipboard.MaxPngImageMB,
		MaxNonPngImageMB:             cfg.Clipboard.MaxNonPngImageMB,
		ThemeColorPath:               cfg.ThemeColorPath,
		ConfigPath:                   cfg.ConfigPath,
		CopyHook:                     cfg.CopyHook,
		PollInterval:                 cfg.Clipboard.PollInterval,
		RemoteClipboardsPollInterval: cfg.RemoteClipboards.PollInterval,
		RemoteClipboardsMaxHistory:   cfg.RemoteClipboards.MaxHistory,
		PeersPollInterval:            cfg.Peers.PollInterval,
		PeersMDNSInterface:           cfg.Peers.MDNSInterface,
		DisableRemoteClipboards:      cfg.RemoteClipboards.Disable,
		ManualPeersList:              cfg.Peers.List,
		SyncServerPort:               cfg.SyncServer.Port,
	})

	wailsApp.RegisterService(application.NewService(service))
	win := wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             "main",
		Hidden:           startHidden,
		Title:            appID,
		Width:            1024,
		Height:           768,
		BackgroundColour: application.NewRGB(26, 27, 38),
		URL:              "/",
		Linux: application.LinuxWindow{
			WebviewGpuPolicy: application.WebviewGpuPolicyNever,
		},
	})

	win.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) {
		controller.Attach(mainWindow{win})
	})
	if trayEnabled {
		service.OnForegroundChange = tray.Setup(wailsApp, win, controller, appName, appIcon, trayMask)
	} else if runtime.GOOS == "darwin" {
		win.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
			e.Cancel()
			wailsApp.Quit()
		})
	}

	if err := wailsApp.Run(); err != nil {
		return err
	}

	return nil
}
