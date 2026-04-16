package utils

import (
	"bytes"
	"image"
	"image/jpeg"
	_ "image/png"
	_ "image/jpeg"
)

func CompressImage(fileBytes []byte) ([]byte, error) {
	img, _, err := image.Decode(bytes.NewReader(fileBytes))
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer

	// Compress to JPEG (adjust quality: 1–100)
	err = jpeg.Encode(&buf, img, &jpeg.Options{
		Quality: 70,
	})
	if err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}