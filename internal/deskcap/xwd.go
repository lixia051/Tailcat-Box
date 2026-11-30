package deskcap

import (
	"encoding/binary"
	"errors"
	"image"
	"image/color"
)

// decodeXWD reads an X Window Dump of a truecolor ZPixmap.
func decodeXWD(raw []byte) (image.Image, error) {
	if len(raw) < 100 {
		return nil, errors.New("bad xwd")
	}
	var order binary.ByteOrder = binary.LittleEndian
	headerSize := binary.LittleEndian.Uint32(raw[0:4])
	if headerSize < 100 || headerSize > 8192 {
		order = binary.BigEndian
		headerSize = binary.BigEndian.Uint32(raw[0:4])
	}
	if headerSize < 100 || int(headerSize) > len(raw) {
		return nil, errors.New("bad xwd")
	}
	u := func(off int) uint32 { return order.Uint32(raw[off : off+4]) }
	width := int(u(16))
	height := int(u(20))
	bpp := int(u(44))
	bpl := int(u(48))
	red := u(56)
	green := u(60)
	blue := u(64)
	ncolors := int(u(76))
	if width <= 0 || height <= 0 || width > 16384 || height > 16384 || bpl <= 0 {
		return nil, errors.New("bad xwd")
	}
	if bpp != 24 && bpp != 32 {
		return nil, errors.New("bad xwd")
	}
	pixOff := int(headerSize) + ncolors*12
	need := pixOff + bpl*height
	if pixOff < 0 || need > len(raw) {
		return nil, errors.New("bad xwd")
	}
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	bytesPer := bpp / 8
	for y := 0; y < height; y++ {
		row := raw[pixOff+y*bpl : pixOff+y*bpl+width*bytesPer]
		for x := 0; x < width; x++ {
			p := order.Uint32(padPixel(row[x*bytesPer : (x+1)*bytesPer]))
			img.SetRGBA(x, y, color.RGBA{
				R: shiftMask(p, red),
				G: shiftMask(p, green),
				B: shiftMask(p, blue),
				A: 255,
			})
		}
	}
	return img, nil
}

func padPixel(b []byte) []byte {
	out := []byte{0, 0, 0, 0}
	copy(out, b)
	return out
}

func shiftMask(p, mask uint32) uint8 {
	if mask == 0 {
		return 0
	}
	shift := 0
	for mask&1 == 0 {
		mask >>= 1
		shift++
	}
	val := (p >> shift) & mask
	if mask < 255 && mask > 0 {
		val = val * 255 / mask
	}
	return uint8(val)
}
