package ui

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"strings"

	"github.com/CapyBlaze/Bitshift/internal/converter"
	"github.com/charmbracelet/lipgloss"
	"golang.org/x/image/draw"
)

func renderPreview(path string, width, height int) string {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Sprintf("Error opening file: %v", err)
	}
	defer f.Close()

	img, format, err := image.Decode(f)
	if err != nil {
		return fmt.Sprintf("Error decoding image: %v", err)
	}

	bounds := img.Bounds()

	info := fmt.Sprintf("Format: %s\nFile Size: %s\nOriginal Size: %dx%d\n\n", 
		strings.ToUpper(format), humanSize(path), bounds.Dx(), bounds.Dy())

	return info + renderImage(img, width, height)
}

func renderImage(img image.Image, width, height int) string {
	bounds := img.Bounds()
	
	targetW, targetH := width, height*2
	if targetW < 8 {
		targetW = 8
	}

	if targetH < 4 {
		targetH = 4
	}

	var builder strings.Builder
	builder.WriteString(info)

	dst := image.NewRGBA(image.Rect(0, 0, targetW, targetH))
	draw.CatmullRom.Scale(dst, dst.Bounds(), img, bounds, draw.Over, nil)

	for y := 0; y < targetH-1; y += 2 {
		for x := 0; x < targetW; x++ {
			t := color.RGBAModel.Convert(dst.At(x, y)).(color.RGBA)
			bCol := color.RGBAModel.Convert(dst.At(x, y+1)).(color.RGBA)

			if t.A == 0 {
				t = color.RGBA{R: 0, G: 0, B: 0, A: 255}
			}

			if bCol.A == 0 {
				bCol = color.RGBA{R: 0, G: 0, B: 0, A: 255}
			}

			fg := lipgloss.Color(fmt.Sprintf("#%02x%02x%02x", t.R, t.G, t.B))
			bg := lipgloss.Color(fmt.Sprintf("#%02x%02x%02x", bCol.R, bCol.G, bCol.B))

			builder.WriteString(
				lipgloss.NewStyle().
					Foreground(fg).
					Background(bg).
					Render("▀"),
			)
		}

		builder.WriteString("\n")
	}

	return strings.TrimRight(builder.String(), "\n")
}

func humanSize(path string) string {
	info, err := os.Stat(path)
	if err != nil {
		return "N/A"
	}

	return converter.FormatBytes(info.Size())
}
