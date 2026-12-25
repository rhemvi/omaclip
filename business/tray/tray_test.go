package tray

import "testing"

func TestResolve(t *testing.T) {
	for _, tt := range []struct {
		name                  string
		enable, startHidden   bool
		host, enabled, hidden bool
	}{
		{name: "defaults", host: true},
		{name: "hidden alone", startHidden: true, host: true},
		{name: "tray only", enable: true, host: true, enabled: true},
		{name: "start in tray", enable: true, startHidden: true, host: true, enabled: true, hidden: true},
		{name: "missing host", enable: true, startHidden: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			enabled, hidden := resolve(tt.enable, tt.startHidden, func() bool {
				if !tt.enable {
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
