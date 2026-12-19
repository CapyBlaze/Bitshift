package converter

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/disintegration/imaging"
	"github.com/gen2brain/webp"
	"github.com/sergeymakinen/go-bmp"
	"github.com/sergeymakinen/go-ico"
	"golang.org/x/image/draw"
	"golang.org/x/image/tiff"
)

type Format string

const (
	FormatJPG  Format = "jpg"
	FormatPNG  Format = "png"
	FormatICO  Format = "ico"
	FormatWEBP Format = "webp"
	FormatBMP  Format = "bmp"
	FormatTIFF Format = "tiff"
	FormatGIF  Format = "gif"
)

type Preset struct {
	Key     string
	Name    string
	Format  Format
	Quality int
	Sizes   []int
	MaxDim  int
}

func (p Preset) HasQuality() bool {
	return p.Format == FormatJPG || p.Format == FormatWEBP
}

var DefaultPresets = []Preset{
	{
		Key: 	 "web",
		Name:    "JPG Web",
		Format:  FormatJPG,
		Quality: 85,
	},
	{
		Key: 	 "1920",
		Name:    "JPG 1920px",
		Format:  FormatJPG,
		Quality: 80,
		MaxDim:  1920,
	},
	{
		Key: 	 "thumb",
		Name:    "Miniature 256px",
		Format:  FormatJPG,
		Quality: 75,
		MaxDim:  256,
	},
	{
		Key: "png",
		Name:   "PNG Lossless",
		Format: FormatPNG,
		MaxDim: 1080,
	},
	{
		Key:    "png1080",
		Name:   "PNG 1080px",
		Format: FormatPNG,
		MaxDim: 1080,
	},
	{
		Key:    "ico",
		Name:   "Favicon ICO",
		Format: FormatICO,
		Sizes:  []int{16, 32, 48, 64, 128, 256},
	},
	{
		Key:     "webp",
		Name:    "WebP",
		Format:  FormatWEBP,
		Quality: 80,
	},
	{
		Key:    "bmp",
		Name:   "BMP",
		Format: FormatBMP,
	},
	{
		Key:    "tiff",
		Name:   "TIFF",
		Format: FormatTIFF,
	},
	{
		Key:    "gif",
		Name:   "GIF",
		Format: FormatGIF,
	},
}

type Result struct {
	InputPath   string
	OutputPath  string
	InputBytes  int64
	OutputBytes int64
	DeltaPct    float64
}

func CollectImages(root string, recursive bool) []string {
	var out []string
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}

		if d.IsDir() {
			if p == root {
				return nil
			}

			if !recursive || strings.HasPrefix(d.Name(), ".") || d.Name() == OutSubDir {
				return filepath.SkipDir
			}

			return nil
		}

		if IsSupportedImage(p) {
			out = append(out, p)
		}

		return nil
	})

	return out
}

func load(srcPath string, p Preset) (image.Image, error) {
	in, err := os.Open(srcPath)
	if err != nil {
		return nil, err
	}
	defer in.Close()

	img, err := image.Decode(in, imaging.AutoOrientation(true))
	if err != nil {
		return nil, fmt.Errorf("failed to decode image: %w", err)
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
	default:
		return fmt.Errorf("unsupported output format: %s", p.Format)
	}
}

type countWriter struct {
	n int64
}

func (c *countWriter) Write(b []byte) (int, error) {
	c.n += int64(len(b))
	return len(b), nil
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

	after, _, err := image.Decode(bytes.NewReader(buf.Bytes()))
	return int64(buf.Len()), after, err
}

func IsSupportedImage(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".jpg", ".jpeg", ".png", ".gif", ".ico", ".webp", ".bmp", ".tif", ".tiff":
		return true
	default:
		return false
	}
}

func ConvertFile(srcPath, outDir string, preset Preset) (Result, error) {
	const OutSubDir = "bitshift_out"

	srcDir := filepath.Dir(srcPath)
	outputBase := base
	if outDir == srcDir && strings.EqualFold(filepath.Ext(srcPath), "." + ext) {
		outputBase = base + "_converted"
	}

	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return res, err
	}
	outPath := nextAvailablePath(outDir, outputBase, ext)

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

	img, err := load(srcPath, preset)

	img, err := image.Decode(in, imaging.AutoOrientation(true))
	if err != nil {
		return res, fmt.Errorf("failed to decode image: %w", err)
	}

	if preset.MaxDim > 0 {
		img = imaging.Fit(img, preset.MaxDim, preset.MaxDim, imaging.Lanczos)
	}

	srcDir := filepath.Dir(srcPath)
	base := baseNameWithoutExt(srcPath)
	ext := string(preset.Format)

	outputBase := base
	if strings.EqualFold(filepath.Ext(srcPath), "."+ext) {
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
		err = jpeg.Encode(out, flattenOnWhite(img), &jpeg.Options{Quality: q})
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

func flattenOnWhite(src image.Image) image.Image {
	b := src.Bounds()
	dst := image.NewRGBA(b)
	draw.Draw(dst, b, image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.Draw(dst, b, src, b.Min, draw.Over)
	return dst
}

func resizeSquare(src image.Image, size int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, size, size))
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()

	var r image.Rectangle
	if w > h {
		nh := max(1, size*h/w)
		y := (size - nh) / 2
		r = image.Rect(0, y, size, y+nh)
	} else {
		nw := max(1, size*w/h)
		x := (size - nw) / 2
		r = image.Rect(x, 0, x+nw, size)
	}

	draw.CatmullRom.Scale(dst, r, src, b, draw.Over, nil)
	return dst
}

func FormatBytes(n int64) string {
	size := float64(n)
	units := []string{"o", "Ko", "Mo", "Go", "To"}
	i := 0
	for size >= 1024 && i < len(units)-1 {
		size /= 1024
		i++
	}

	if i == 0 {
		return fmt.Sprintf("%d %s", int(size), units[i])
	}

	return fmt.Sprintf("%.2f %s", size, units[i])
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
