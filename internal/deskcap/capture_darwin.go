//go:build darwin

package deskcap

import (
	"bytes"
	"image"
	"image/jpeg"
	"os"
	"os/exec"
	"strings"
)

// grab uses the system screencapture tool. The first grant is in System Settings.
// Later captures do not show a picker.
func grab() (image.Image, error) {
	f, err := os.CreateTemp("", "tailcat-desk-*.jpg")
	if err != nil {
		return nil, err
	}
	name := f.Name()
	_ = f.Close()
	defer os.Remove(name)

	cmd := exec.Command("screencapture", "-x", "-t", "jpg", name)
	out, err := cmd.CombinedOutput()
	if err != nil {
		text := strings.ToLower(string(out))
		if strings.Contains(text, "permission") || strings.Contains(text, "could not create image") || strings.Contains(text, "not permitted") {
			return nil, ErrPermission
		}
		return nil, ErrPermission
	}
	raw, err := os.ReadFile(name)
	if err != nil || len(raw) < 8 {
		return nil, ErrPermission
	}
	img, err := jpeg.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	return img, nil
}
