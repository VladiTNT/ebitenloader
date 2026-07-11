package ebitenloader

import (
	"errors"
	"io"

	"github.com/hajimehoshi/ebiten/v2/audio/mp3"
	"github.com/hajimehoshi/ebiten/v2/audio/vorbis"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"
)

var (
	ErrInvalidFormat = errors.New("ebitenloader: invalid audio format")
)

// Decodes the src with the provided decoder.
func DecodeAudioF32Stream(src io.Reader, enc AudioEncoding) (AudioStream, error) {
	switch enc {
	case MP3:
		return mp3.DecodeF32(src)
	case WAV:
		return wav.DecodeF32(src)
	case VORBIS:
		return vorbis.DecodeF32(src)
	default:
		return nil, ErrInvalidFormat
	}
}

// Turns a stream into it's fully loaded AudioData.
func DecodeAudioData(stream AudioStream) (AudioData, error) {
	return io.ReadAll(stream)
}
