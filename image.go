package ebitenloader

import (
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"

	"github.com/hajimehoshi/ebiten/v2"
)

// Just decodes a reader into an ebiten image.
func DecodeImage(src io.Reader) (*ebiten.Image, error) {
	img, _, err := image.Decode(src)
	if err != nil {
		return nil, err
	}

	return ebiten.NewImageFromImage(img), nil
}
