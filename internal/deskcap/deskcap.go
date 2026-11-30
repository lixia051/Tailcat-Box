// Package deskcap grabs the whole desktop without a screen picker.
// Windows uses GDI on the virtual screen. macOS uses screencapture after
// Screen Recording is allowed. Linux uses grim on Wayland and xwd on X11.
package deskcap

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"math"
	"sync"
)

// ErrPermission means the OS will not capture until the user grants screen recording.
var ErrPermission = errors.New("Screen recording permission is not granted.")

// ErrUnavailable means this session has no silent capture path.
var ErrUnavailable = errors.New("Screen sharing is unavailable on this system.")

var grabMu sync.Mutex

// JPEG returns one desktop frame scaled to fit maxW by maxH.
func JPEG(maxW, maxH int) ([]byte, error) {
	grabMu.Lock()
	defer grabMu.Unlock()
	img, err := grab()
	if err != nil {
		return nil, err
	}
	fitted := fit(img, maxW, maxH)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, fitted, &jpeg.Options{Quality: 72}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func fit(src image.Image, maxW, maxH int) image.Image {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return src
	}
	if maxW < 1 {
		maxW = w
	}
	if maxH < 1 {
		maxH = h
	}
	if w <= maxW && h <= maxH {
		return src
	}
	scale := math.Min(float64(maxW)/float64(w), float64(maxH)/float64(h))
	nw := int(math.Max(1, math.Round(float64(w)*scale)))
	nh := int(math.Max(1, math.Round(float64(h)*scale)))
	dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
	for y := 0; y < nh; y++ {
		sy := b.Min.Y + y*h/nh
		for x := 0; x < nw; x++ {
			sx := b.Min.X + x*w/nw
			dst.Set(x, y, src.At(sx, sy))
		}
	}
	return dst
}
