//go:build linux

package deskcap

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"os/exec"
	"strings"
)

// grab prefers a silent X11 dump. On Wayland, grim uses the portal; the first
// prompt can be remembered by the compositor, later captures stay quiet.
func grab() (image.Image, error) {
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		return grabGrim()
	}
	if os.Getenv("DISPLAY") == "" {
		return nil, ErrUnavailable
	}
	return grabXWD()
}

func grabGrim() (image.Image, error) {
	cmd := exec.Command("grim", "-t", "png", "-")
	out, err := cmd.Output()
	if err != nil {
		text := strings.ToLower(err.Error())
		if ee, ok := err.(*exec.ExitError); ok {
			text += " " + strings.ToLower(string(ee.Stderr))
		}
		if strings.Contains(text, "permission") || strings.Contains(text, "denied") || strings.Contains(text, "cancelled") {
			return nil, ErrPermission
		}
		if strings.Contains(text, "executable file not found") || strings.Contains(text, "not found") {
			return nil, ErrUnavailable
		}
		return nil, ErrUnavailable
	}
	img, err := png.Decode(bytes.NewReader(out))
	if err != nil {
		return nil, err
	}
	return img, nil
}

func grabXWD() (image.Image, error) {
	cmd := exec.Command("xwd", "-root", "-silent")
	out, err := cmd.Output()
	if err != nil {
		if ee, ok := err.(*exec.Error); ok && ee.Err == exec.ErrNotFound {
			return nil, ErrUnavailable
		}
		return nil, ErrUnavailable
	}
	return decodeXWD(out)
}
