package ebitenloader

import (
	"io"
	"io/fs"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// An AssetLoader is a wrapper around an fs.FS that loads assets with it's methods and handle's IO/Encoding
// errors with the provided error handling function (meant to be used for logging).
type AssetLoader struct {
	FileSystem fs.FS
	HandleErr  func(err error)
}

// Constructor for AssetLoader.
func NewAssetLoader(fs fs.FS, handleErr func(err error)) *AssetLoader {
	return &AssetLoader{
		FileSystem: fs,
		HandleErr:  handleErr,
	}
}

// Loads raw byte data from the file. If an error occurs it will return DefaultBytes.
func (al *AssetLoader) LoadBytes(path string) []byte {
	f, err := al.FileSystem.Open(path)
	if err != nil {
		al.HandleErr(err)
		return DefaultBytes
	}
	defer f.Close()

	p, err := io.ReadAll(f)
	if err != nil {
		al.HandleErr(err)
		return DefaultBytes
	}

	return p
}

// Loads an image from the file (PNG or JPEG). If an error occurs it will return the DefaultImage.
func (al *AssetLoader) LoadImage(path string) *ebiten.Image {
	f, err := al.FileSystem.Open(path)
	if err != nil {
		al.HandleErr(err)
		return DefaultImage
	}
	defer f.Close()

	img, err := DecodeImage(f)
	if err != nil {
		al.HandleErr(err)
		return DefaultImage
	}

	return img
}

// Loads an image and then runs the ParseSprites function.
func (al *AssetLoader) LoadSpritesFromSheet(path string, spN, spWidth, spHeight, sheetWidth int) []*ebiten.Image {
	srcImg := al.LoadImage(path)
	return ParseSprites(srcImg, spN, spWidth, spHeight, sheetWidth)
}

// Loads a font, if an error occurs it will return nil.
func (al *AssetLoader) LoadFont(path string) *text.GoTextFaceSource {
	f, err := al.FileSystem.Open(path)
	if err != nil {
		al.HandleErr(err)
		return nil
	}
	defer f.Close()

	font, err := text.NewGoTextFaceSource(f)
	if err != nil {
		al.HandleErr(err)
		return nil
	}

	return font
}

// Loads an AudioStream, if an error occurs it will return nil.
func (al *AssetLoader) LoadAudioStream(path string, enc AudioEncoding) (AudioStream, io.Closer) {
	f, err := al.FileSystem.Open(path)
	if err != nil {
		al.HandleErr(err)
		return nil, f
	}

	stream, err := DecodeAudioF32Stream(f, enc)
	if err != nil {
		al.HandleErr(err)
		return nil, f
	}

	return stream, f
}

// Loads AudioData, if an error occurs it will return DefaultBytes.
func (al *AssetLoader) LoadAudioData(path string, enc AudioEncoding) AudioData {
	stream, closer := al.LoadAudioStream(path, enc)
	defer closer.Close()

	p, err := DecodeAudioData(stream)
	if err != nil {
		al.HandleErr(err)
		return DefaultBytes
	}

	return p
}

// Loads a shader file, if an error occurs it will return nil.
func (al *AssetLoader) LoadShader(path string) *ebiten.Shader {
	sh, err := ebiten.NewShader(al.LoadBytes(path))
	if err != nil {
		al.HandleErr(err)
		return nil
	}

	return sh
}
