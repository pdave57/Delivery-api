// utils/image.go
//
// In-memory image compression and resizing.
// Produces two variants from any uploaded image:
//
//   - Photo     (800×800 px, JPEG q85) — full-size display
//   - Thumbnail (64×64 px,  JPEG q70) — list views, small previews
//
// No files are written to disk.

package utils

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io"
	"mime/multipart"

	"github.com/gabriel-vasile/mimetype"
)

// ImageVariant holds a resized, compressed image ready for upload.
type ImageVariant struct {
	Data        []byte
	Width       int
	Height      int
	ContentType string // always "image/jpeg"
	Label       string // "photo" | "thumbnail"
}

// ProcessedImage is the result of processing one uploaded file.
type ProcessedImage struct {
	Photo     ImageVariant
	Thumbnail ImageVariant
}

const (
	photoSize    = 800 // px — square
	thumbnailSize = 64  // px — square
	photoQuality  = 85
	thumbQuality  = 70
)

var allowedInputMIME = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/webp": true,
	"image/gif":  true,
}

const maxUploadBytes = 5 << 20 // 5 MB

// ProcessUpload reads a multipart file, validates it, then returns
// both the photo and thumbnail variants as in-memory JPEG bytes.
func ProcessUpload(fh *multipart.FileHeader) (*ProcessedImage, error) {
	if fh.Size > maxUploadBytes {
		return nil, fmt.Errorf("file too large: maximum is 5 MB, got %.1f MB",
			float64(fh.Size)/(1<<20))
	}

	f, err := fh.Open()
	if err != nil {
		return nil, fmt.Errorf("cannot open upload: %w", err)
	}
	defer f.Close()

	raw, err := io.ReadAll(f)
	if err != nil {
		return nil, fmt.Errorf("cannot read upload: %w", err)
	}

	// Detect MIME from magic bytes — never trust Content-Type header
	mime := mimetype.Detect(raw)
	if !allowedInputMIME[mime.String()] {
		return nil, fmt.Errorf("unsupported file type %q — accepted: jpeg, png, webp, gif", mime.String())
	}

	img, err := decodeImage(raw, mime.String())
	if err != nil {
		return nil, fmt.Errorf("cannot decode image: %w", err)
	}

	photoBytes, err := resizeAndEncode(img, photoSize, photoQuality)
	if err != nil {
		return nil, fmt.Errorf("photo resize failed: %w", err)
	}

	thumbBytes, err := resizeAndEncode(img, thumbnailSize, thumbQuality)
	if err != nil {
		return nil, fmt.Errorf("thumbnail resize failed: %w", err)
	}

	return &ProcessedImage{
		Photo: ImageVariant{
			Data:        photoBytes,
			Width:       photoSize,
			Height:      photoSize,
			ContentType: "image/jpeg",
			Label:       "photo",
		},
		Thumbnail: ImageVariant{
			Data:        thumbBytes,
			Width:       thumbnailSize,
			Height:      thumbnailSize,
			ContentType: "image/jpeg",
			Label:       "thumbnail",
		},
	}, nil
}

func decodeImage(raw []byte, mimeType string) (image.Image, error) {
	r := bytes.NewReader(raw)
	switch mimeType {
	case "image/jpeg":
		return jpeg.Decode(r)
	case "image/png":
		return png.Decode(r)
	default:
		img, _, err := image.Decode(r)
		return img, err
	}
}

func resizeAndEncode(src image.Image, size, quality int) ([]byte, error) {
	cropped := centreCrop(src)
	scaled := scale(cropped, size)

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, scaled, &jpeg.Options{Quality: quality}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func centreCrop(src image.Image) image.Image {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	side := w
	if h < w {
		side = h
	}
	x0 := b.Min.X + (w-side)/2
	y0 := b.Min.Y + (h-side)/2
	cropRect := image.Rect(x0, y0, x0+side, y0+side)
	dst := image.NewRGBA(image.Rect(0, 0, side, side))
	draw.Draw(dst, dst.Bounds(), src, cropRect.Min, draw.Src)
	return dst
}

func scale(src image.Image, size int) image.Image {
	srcB := src.Bounds()
	srcW := srcB.Dx()
	srcH := srcB.Dy()
	dst := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			srcX := srcB.Min.X + x*srcW/size
			srcY := srcB.Min.Y + y*srcH/size
			dst.Set(x, y, src.At(srcX, srcY))
		}
	}
	return dst
}