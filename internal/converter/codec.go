package converter

import (
	"bytes"
	"fmt"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/disintegration/imaging"
	"github.com/gen2brain/avif"
	"github.com/gen2brain/heic"
	"github.com/gen2brain/webp"
	"github.com/sergeymakinen/go-bmp"
	"github.com/sergeymakinen/go-ico"
	"golang.org/x/image/tiff"
)

const avifSpeed = 8

func Decode(srcPath string) (image.Image, error) {
	in, err := os.Open(srcPath)
	if err != nil {
		return nil, err
	}
	defer in.Close()

	switch strings.ToLower(filepath.Ext(srcPath)) {
	case ".heic", ".heif":
		img, err := heic.Decode(in)
		if err != nil {
			return nil, fmt.Errorf("failed to decode HEIC/HEIF image: %w", err)
		}
		return img, nil

	case ".avif":
		img, err := avif.Decode(in, avif.Options{AutoRotate: true})
		if err != nil {
			return nil, fmt.Errorf("failed to decode AVIF image: %w", err)
		}
		return img, nil
	}

	img, err := imaging.Decode(in, imaging.AutoOrientation(true))
	if err != nil {
		return nil, fmt.Errorf("failed to decode image: %w", err)
	}

	return img, nil
}

func load(srcPath string, p Preset) (image.Image, error) {
	img, err := Decode(srcPath)
	if err != nil {
		return nil, err
	}

	if p.MaxDim > 0 {
		img = imaging.Fit(img, p.MaxDim, p.MaxDim, imaging.Lanczos)
	}

	return img, nil
}

func encode(w io.Writer, img image.Image, p Preset) error {
	switch p.Format {
	case FormatJPG:
		q := p.Quality
		if q <= 0 || q > 100 {
			q = 85
		}
		return jpeg.Encode(w, flattenOnWhite(img), &jpeg.Options{Quality: q})
	case FormatPNG:
		enc := png.Encoder{CompressionLevel: png.DefaultCompression}
		return enc.Encode(w, img)
	case FormatICO:
		sizes := p.Sizes
		if len(sizes) == 0 {
			sizes = []int{16, 32, 48, 64, 128, 256}
		}

		frames := make([]image.Image, 0, len(sizes))
		for _, size := range sizes {
			frames = append(frames, resizeSquare(img, size))
		}

		return ico.EncodeAll(w, frames)
	case FormatWEBP:
		q := p.Quality
		if q <= 0 || q > 100 {
			q = 80
		}
		return webp.Encode(w, img, webp.Options{Quality: q})
	case FormatBMP:
		return bmp.Encode(w, img)
	case FormatTIFF:
		return tiff.Encode(w, img, &tiff.Options{Compression: tiff.Deflate})
	case FormatGIF:
		return gif.Encode(w, img, nil)
	case FormatAVIF:
		q := p.Quality
		if q <= 0 || q > 100 {
			q = 60
		}
		return avif.Encode(w, img, avif.Options{Quality: q, QualityAlpha: q, Speed: avifSpeed})
	default:
		return fmt.Errorf("unsupported output format: %s", p.Format)
	}
}

func Simulate(srcPath string, p Preset) (int64, image.Image, error) {
	img, err := load(srcPath, p)
	if err != nil {
		return 0, nil, err
	}

	var buf bytes.Buffer
	if err := encode(&buf, img, p); err != nil {
		return 0, nil, err
	}

	after, _, derr := image.Decode(bytes.NewReader(buf.Bytes()))
	if derr != nil && p.Format == FormatAVIF {
		after, derr = avif.Decode(bytes.NewReader(buf.Bytes()))
	}

	return int64(buf.Len()), after, nil
}