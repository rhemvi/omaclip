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

// Resolve keeps the window accessible when no tray host is available.
func Resolve(enable, startHidden bool) (enabled, hidden bool) {
	return resolve(enable, startHidden, available)
}

func resolve(enable, startHidden bool, available func() bool) (enabled, hidden bool) {
	enabled = enable && available()
	return enabled, enabled && startHidden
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

// Setup installs the tray and returns a callback for theme foreground changes.
func Setup(app *application.App, window *application.WebviewWindow, appName string, fallback, maskPNG []byte) func(string) {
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
	menu.Add("Show " + appName).OnClick(func(*application.Context) { show() })
	menu.Add("Hide " + appName).OnClick(func(*application.Context) { window.Hide() })
	menu.AddSeparator()
	menu.Add("Quit " + appName).OnClick(func(*application.Context) { app.Quit() })

	tray := app.SystemTray.New()
	tray.SetIcon(fallback)
	if runtime.GOOS == "linux" {
		tray.SetLabel(appName)
	} else {
		tray.SetTooltip(appName)
	}
	tray.SetMenu(menu)
	tray.OnClick(func() {
		if window.IsVisible() && !window.IsMinimised() {
			window.Hide()
			return
		}
		show()
	})
	return iconUpdater(fallback, maskPNG, func(data []byte) { tray.SetIcon(data) })
}
