package main

import (
	"testing"

	"github.com/rhemvi/omaclip/business/window"
)

func TestWindowAction(t *testing.T) {
	for _, tt := range []struct {
		name string
		cfg  appConfig
		want window.Action
	}{
		{"ordinary", appConfig{}, window.Show},
		{"show", appConfig{Show: true}, window.Show},
		{"hide", appConfig{Hide: true}, window.Hide},
		{"toggle", appConfig{Toggle: true}, window.Toggle},
		{"show and hide", appConfig{Show: true, Hide: true}, ""},
		{"show and toggle", appConfig{Show: true, Toggle: true}, ""},
		{"hide and toggle", appConfig{Hide: true, Toggle: true}, ""},
		{"all", appConfig{Show: true, Hide: true, Toggle: true}, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.cfg.windowAction()
			if got != tt.want || (err != nil) != (tt.want == "") {
				t.Fatalf("got action %q, error %v, want %q (empty means conflict)", got, err, tt.want)
			}
		})
	}
}

func TestStartHidden(t *testing.T) {
	for _, tt := range []struct {
		name         string
		cfg          appConfig
		hidden, want bool
	}{
		{"normal", appConfig{}, false, false},
		{"start in tray", appConfig{}, true, true},
		{"explicit show", appConfig{Show: true}, true, false},
		{"explicit toggle", appConfig{Toggle: true}, true, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			tt.cfg.Tray.Enable = true
			tt.cfg.Tray.StartHidden = tt.hidden
			if got := tt.cfg.startHidden(); got != tt.want {
				t.Fatalf("got hidden=%t, want %t", got, tt.want)
			}
		})
	}
}
