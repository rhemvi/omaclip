package tray

import (
	"bytes"
	"image/color"
	"image/png"
	"os"
	"testing"
)

func TestIconThemeChanges(t *testing.T) {
	maskPNG, err := os.ReadFile("../../build/trayicon.png")
	if err != nil {
		t.Fatal(err)
	}
	fallback := []byte("full-color icon")
	var data []byte
	update := iconUpdater(fallback, maskPNG, func(icon []byte) { data = icon })
	for _, tc := range []struct {
		foreground string
		want       color.NRGBA
	}{
		{"#A9B1D6", color.NRGBA{0xa9, 0xb1, 0xd6, 255}},
		{"#4c4f69", color.NRGBA{0x4c, 0x4f, 0x69, 255}},
	} {
		update(tc.foreground)
		icon, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		var clear, solid, edge bool
		for y := range icon.Bounds().Dy() {
			for x := range icon.Bounds().Dx() {
				pixel := color.NRGBAModel.Convert(icon.At(x, y)).(color.NRGBA)
				switch pixel.A {
				case 0:
					clear = true
				case 255:
					solid = true
					if pixel != tc.want {
						t.Fatalf("foreground %s: got %v", tc.foreground, pixel)
					}
				default:
					edge = true
				}
			}
		}
		if !clear || !solid || !edge {
			t.Fatal("expected opaque strokes, transparent gaps and antialiased edges")
		}
	}
	for _, invalid := range []string{"", "#xyzxyz", "#12345"} {
		data = nil
		update(invalid)
		if !bytes.Equal(data, fallback) {
			t.Fatalf("foreground %q did not restore the full-color icon", invalid)
		}
	}
}
