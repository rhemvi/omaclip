// Package tray manages the optional Omaclip system tray.
package tray

import (
	"context"
	"runtime"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// Config controls tray integration and initial window visibility.
type Config struct {
	Enable      bool `conf:"default:false,help:enable the system tray and hide the window on close"`
	StartHidden bool `conf:"default:false,help:start with the window hidden when the system tray is enabled"`
}

// Resolve keeps the window accessible when no tray host is available.
func (cfg Config) Resolve() (enabled, hidden bool) {
	return cfg.resolve(available)
}

func (cfg Config) resolve(available func() bool) (enabled, hidden bool) {
	enabled = cfg.Enable && available()
	return enabled, enabled && cfg.StartHidden
}

// Check for a Linux tray host before hiding the only window.
func available() bool {
	if runtime.GOOS != "linux" {
		return true
	}

	bus, err := dbus.SessionBus()
	if err != nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	const watcher = "org.kde.StatusNotifierWatcher"
	obj := bus.Object(watcher, "/StatusNotifierWatcher")
	var host dbus.Variant
	err = obj.CallWithContext(ctx, "org.freedesktop.DBus.Properties.Get", 0,
		watcher, "IsStatusNotifierHostRegistered").Store(&host)
	return err == nil && host.Value() == true
}

// Setup adds the tray menu and hides the main window on close.
func Setup(app *application.App, window *application.WebviewWindow, icon []byte) {
	show := func() {
		window.Show()
		if window.IsMinimised() {
			window.UnMinimise()
		}
		window.Focus()
	}

	window.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		e.Cancel()
		window.Hide()
	})

	menu := app.NewMenu()
	menu.Add("Show Omaclip").OnClick(func(*application.Context) { show() })
	menu.Add("Hide Omaclip").OnClick(func(*application.Context) { window.Hide() })
	menu.AddSeparator()
	menu.Add("Quit Omaclip").OnClick(func(*application.Context) { app.Quit() })

	tray := app.SystemTray.New()
	tray.SetIcon(icon)
	tray.SetTooltip("Omaclip")
	tray.SetMenu(menu)
	tray.OnClick(func() {
		if window.IsVisible() && !window.IsMinimised() {
			window.Hide()
			return
		}
		show()
	})
}
