package converter

import (
	"errors"
	"fmt"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	"github.com/sergeymakinen/go-ico"
	"golang.org/x/image/draw"
)

type Format string

const (
	FormatJPG Format = "jpg"
	FormatPNG Format = "png"
	FormatICO Format = "ico"
)

type Preset struct {
	Name 	string
	Format 	Format
	Quality int
	Sizes 	[]int
}

var DefaultPresets = []Preset {
	{
		Name: "JPG Web (85%)",
		Format: FormatJPG,
		Quality: 85,
	},
	{
		Name: "PNG Lossless",
		Format: FormatPNG,
	},
	{
		Name: "Favicon ICO",
		Format: FormatICO,
		Sizes: []int{16, 32, 48, 64, 128, 256},
	},
}

type Result struct {
	InputPath  	string
	OutputPath 	string
	InputBytes 	int64
	OutputBytes int64
	DeltaPct 	float64
}


func IsSupportedImage(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".jpg", ".jpeg", ".png", ".gif", ".ico":
		return true
	default:
		return false
	}
}

func ConvertFile(srcPath, outDir string, preset Preset) (Result, error) {
	var res Result
	res.InputPath = srcPath

	info, err := os.Stat(srcPath)
	if err != nil {
		return res, err
	}

	if info.IsDir() {
		return res, errors.New("source path is a directory")
	}

	res.InputBytes = info.Size()

	in, err := os.Open(srcPath)
	if err != nil {
		return res, err
	}
	defer in.Close()

	img, _, err := image.Decode(in)
	if err != nil {
		return res, fmt.Errorf("failed to decode image: %w", err)
	}

	srcDir := filepath.Dir(srcPath)
	base := baseNameWithoutExt(srcPath)
	ext := string(preset.Format)

	outputBase := base
	if strings.EqualFold(filepath.Ext(srcPath), "." + ext) {
		outputBase = base + "_converted"
	}

	outPath := nextAvailablePath(srcDir, outputBase, ext)
	out, err := os.Create(outPath)
	if err != nil {
		return res, fmt.Errorf("failed to create output file: %w", err)
	}

	switch preset.Format {
	case FormatJPG:
		q := preset.Quality
		if q <= 0 || q > 100 {
			q = 85
		}
		err = jpeg.Encode(out, img, &jpeg.Options{Quality: q})
	case FormatPNG:
		enc := png.Encoder{CompressionLevel: png.DefaultCompression}
		err = enc.Encode(out, img)
	case FormatICO:
		sizes := preset.Sizes
		if len(sizes) == 0 {
			sizes = []int{16, 32, 48, 64, 128, 256}
		}
		frames := make([]image.Image, 0, len(sizes))
		for _, size := range sizes {
			frames = append(frames, resizeSquare(img, size))
		}
		err = ico.EncodeAll(out, frames)
	default:
		err = fmt.Errorf("unsupported output format: %s", preset.Format)
	}

	closeErr := out.Close()
	if err != nil {
		_ = os.Remove(outPath)
		return res, err
	}

	if closeErr != nil {
		return res, closeErr
	}

	outInfo, err := os.Stat(outPath)
	if err != nil {
		return res, err
	}

	res.OutputPath = outPath
	res.OutputBytes = outInfo.Size()
	if res.InputBytes > 0 {
		res.DeltaPct = float64(res.OutputBytes-res.InputBytes) / float64(res.InputBytes) * 100
	}

	return res, nil
}

func resizeSquare(src image.Image, size int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, size, size))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Over, nil)
	return dst
}

func baseNameWithoutExt(path string) string {
	base := filepath.Base(path)
	ext := filepath.Ext(base)
	return strings.TrimSuffix(base, ext)
}

func nextAvailablePath(dir, base, ext string) string {
	candidate := filepath.Join(dir, fmt.Sprintf("%s.%s", base, ext))
	if _, err := os.Stat(candidate); os.IsNotExist(err) {
		return candidate
	}

	for i := 1; ; i++ {
		candidate = filepath.Join(dir, fmt.Sprintf("%s_%d.%s", base, i, ext))
		if _, err := os.Stat(candidate); os.IsNotExist(err) {
			return candidate
		}
	}
}

var _ = gif.Decode
