package tray

import (
	"bytes"
	_ "embed"
	"encoding/hex"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log/slog"
)

//go:embed clipboard.png
var clipboardPNG []byte

// iconUpdater uses the clipboard's alpha channel so antialiased edges survive recoloring.
func iconUpdater(fallback []byte, setIcon func([]byte)) func(string) {
	mask, err := png.Decode(bytes.NewReader(clipboardPNG))
	if err != nil {
		slog.Error("could not decode tray icon", "error", err)
		return nil
	}

	return func(foreground string) {
		var rgb [3]byte
		if len(foreground) != 7 || foreground[0] != '#' {
			setIcon(fallback)
			return
		}
		if _, err := hex.Decode(rgb[:], []byte(foreground[1:])); err != nil {
			setIcon(fallback)
			return
		}

		ink := image.NewUniform(color.NRGBA{R: rgb[0], G: rgb[1], B: rgb[2], A: 255})
		icon := image.NewNRGBA(mask.Bounds())
		draw.DrawMask(icon, icon.Bounds(), ink, image.Point{}, mask, image.Point{}, draw.Src)
		var buf bytes.Buffer
		if err := png.Encode(&buf, icon); err != nil {
			slog.Error("could not encode tray icon", "error", err)
			return
		}
		setIcon(buf.Bytes())
	}
}
