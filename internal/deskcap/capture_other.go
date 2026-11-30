//go:build !windows && !darwin && !linux

package deskcap

import "image"

func grab() (image.Image, error) {
	return nil, ErrUnavailable
}
