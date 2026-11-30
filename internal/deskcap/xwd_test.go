package deskcap

import (
	"encoding/binary"
	"image"
	"testing"
)

func TestDecodeXWD(t *testing.T) {
	raw := make([]byte, 100+4)
	order := binary.LittleEndian
	order.PutUint32(raw[0:4], 100)
	order.PutUint32(raw[4:8], 7)
	order.PutUint32(raw[16:20], 1)
	order.PutUint32(raw[20:24], 1)
	order.PutUint32(raw[44:48], 32)
	order.PutUint32(raw[48:52], 4)
	order.PutUint32(raw[56:60], 0x00ff0000)
	order.PutUint32(raw[60:64], 0x0000ff00)
	order.PutUint32(raw[64:68], 0x000000ff)
	raw[100], raw[101], raw[102], raw[103] = 0x10, 0x20, 0x30, 0xff
	img, err := decodeXWD(raw)
	if err != nil {
		t.Fatal(err)
	}
	r, g, b, _ := img.At(0, 0).RGBA()
	if r>>8 != 0x30 || g>>8 != 0x20 || b>>8 != 0x10 {
		t.Fatalf("pixel = %x %x %x", r>>8, g>>8, b>>8)
	}
}

func TestFitShrinks(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 100, 50))
	got := fit(src, 40, 40)
	b := got.Bounds()
	if b.Dx() != 40 || b.Dy() != 20 {
		t.Fatalf("size = %dx%d", b.Dx(), b.Dy())
	}
}
