package tray

import "testing"

func TestResolve(t *testing.T) {
	for _, tt := range []struct {
		name                  string
		cfg                   Config
		host, enabled, hidden bool
	}{
		{"defaults", Config{}, true, false, false},
		{"hidden alone", Config{StartHidden: true}, true, false, false},
		{"tray only", Config{Enable: true}, true, true, false},
		{"start in tray", Config{Enable: true, StartHidden: true}, true, true, true},
		{"missing host", Config{Enable: true, StartHidden: true}, false, false, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			enabled, hidden := tt.cfg.resolve(func() bool {
				if !tt.cfg.Enable {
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
