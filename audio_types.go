package ebitenloader

import "io"

// AudioData is just an alias for an array of bytes.
type AudioData []byte

// AudioStream is a format independent audio stream.
type AudioStream interface {
	io.ReadSeeker
	SampleRate() int
	Length() int64
}

// Enum for supported audio encoding by ebiten.
type AudioEncoding int

const (
	MP3 AudioEncoding = iota
	WAV
	VORBIS
)
