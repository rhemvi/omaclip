package main

import "testing"

func TestTrayOptions(t *testing.T) {
	for _, tt := range []struct {
		name                  string
		cfg                   appConfig
		host, enabled, hidden bool
	}{
		{"defaults", appConfig{}, true, false, false},
		{"hidden alone", appConfig{StartHidden: true}, true, false, false},
		{"tray only", appConfig{TrayEnable: true}, true, true, false},
		{"start in tray", appConfig{TrayEnable: true, StartHidden: true}, true, true, true},
		{"missing host", appConfig{TrayEnable: true, StartHidden: true}, false, false, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			enabled, hidden := tt.cfg.trayOptions(func() bool {
				if !tt.cfg.TrayEnable {
					t.Fatal("checked tray availability while disabled")
				}
				return tt.host
			})
			if enabled != tt.enabled || hidden != tt.hidden {
				t.Fatalf("got enabled=%t hidden=%t, want enabled=%t hidden=%t", enabled, hidden, tt.enabled, tt.hidden)
			}
		})
	}
}
