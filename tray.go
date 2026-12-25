package main

import (
	"context"
	_ "embed"
	"runtime"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed build/appicon.png
var trayIcon []byte

func (cfg appConfig) trayOptions(available func() bool) (enabled, hidden bool) {
	enabled = cfg.TrayEnable && available()
	return enabled, enabled && cfg.StartHidden
}

// Check for a Linux tray host before hiding the only window.
func trayAvailable() bool {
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

func setupTray(app *application.App, window *application.WebviewWindow) {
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
	tray.SetIcon(trayIcon)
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
