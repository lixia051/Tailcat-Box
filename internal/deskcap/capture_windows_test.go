//go:build windows

package deskcap

import "testing"

func TestJPEGCapturesDesktop(t *testing.T) {
	raw, err := JPEG(320, 180)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) < 4 || raw[0] != 0xff || raw[1] != 0xd8 {
		t.Fatalf("not a jpeg (%d bytes)", len(raw))
	}
}
