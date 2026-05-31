package core

import (
	"bytes"
	"errors"
	"image"

	// "image"
	"image/jpeg"
	"image/png"
	"os"

	"gonum.org/v1/gonum/mat"
)

const (
	TargetHeight = 128
	TargetWidth  = 128
)

func LoadImageAsVector(filePath string) (*mat.Dense, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	img, err := jpeg.Decode(file)
	if err != nil {
		return nil, err
	}

	vectorSize := TargetHeight * TargetWidth
	data := make([]float64, vectorSize)

	// Dimensi asli image
	bounds := img.Bounds()
	srcW := bounds.Max.X
	srcH := bounds.Max.Y

	idx := 0
	for x := 0; x < TargetWidth; x++ {
		for y := 0; y < TargetHeight; y++ {
			srcX := x * srcW / TargetWidth
			srcY := y * srcH / TargetHeight

			r, g, b, _ := img.At(srcX, srcY).RGBA()

			// Konversi uint32 ke range 0-255
			R := float64(r >> 8)
			G := float64(g >> 8)
			B := float64(b >> 8)

			grayVal := 0.2126*R + 0.7152*G + 0.0722*B

			data[idx] = grayVal
			idx++
		}
	}

	return mat.NewDense(vectorSize, 1, data), nil
}

func ByteArrayToVector(imageData []byte, imageType string) (*mat.Dense, error) {
	var img image.Image
	var err error
	switch imageType {
	case "png":
		img, err = png.Decode(bytes.NewReader(imageData))
	case "jpeg", "jpg":
		img, err = jpeg.Decode(bytes.NewReader(imageData))
	}
	if err != nil {
		return nil, err
	}
	if img == nil {
		return nil, errors.New("image type not recognized")
	}

	vectorSize := TargetHeight * TargetWidth
	data := make([]float64, vectorSize)

	// Dimensi asli image
	bounds := img.Bounds()
	srcW := bounds.Max.X
	srcH := bounds.Max.Y

	idx := 0
	for x := 0; x < TargetWidth; x++ {
		for y := 0; y < TargetHeight; y++ {
			srcX := x * srcW / TargetWidth
			srcY := y * srcH / TargetHeight

			r, g, b, _ := img.At(srcX, srcY).RGBA()

			// Konversi uint32 ke range 0-255
			R := float64(r >> 8)
			G := float64(g >> 8)
			B := float64(b >> 8)

			grayVal := 0.2126*R + 0.7152*G + 0.0722*B

			data[idx] = grayVal
			idx++
		}
	}

	return mat.NewDense(vectorSize, 1, data), nil
}
