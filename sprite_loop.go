package ebitenloader

import (
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// SpriteLoop is just a basic animation loop.
type SpriteLoop struct {
	Frames   []*ebiten.Image
	Interval time.Duration
	Index    int

	lastFrame time.Time
}

// This is a constructor for SpriteLoop.
func NewSpriteLoop(frames []*ebiten.Image, interval time.Duration) *SpriteLoop {
	return &SpriteLoop{
		Frames:   frames,
		Interval: interval,
		Index:    0,

		lastFrame: time.Now(),
	}
}

// This returns the current frame in the loop, this should be in your draw loop.
func (sl *SpriteLoop) Play() *ebiten.Image {
	if time.Since(sl.lastFrame) >= sl.Interval {
		if sl.Index >= len(sl.Frames)-1 {
			sl.Index = 0
		} else {
			sl.Index++
		}
		sl.lastFrame = time.Now()
	}
	return sl.Frames[sl.Index]
}
