package ui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/CapyBlaze/Bitshift/internal/converter"
	"github.com/charmbracelet/lipgloss"
	"github.com/disintegration/imaging"
	"golang.org/x/image/draw"
)

func (m Model) boxHeight() int {
	boxH := m.height - 8
	if boxH < 6 {
		boxH = 12
	}

	return boxH
}

func (m Model) previewRows() int {
	return max(4, (m.boxHeight() - 4) / 2)
} 

func renderPreview(path string, width, height int) string {
	img, err := imaging.Open(path, imaging.AutoOrientation(true))
	if err != nil {
		return fmt.Sprintf("Error decoding image: %v", err)
	}

	bounds := img.Bounds()
	format := strings.ToUpper(strings.TrimPrefix(filepath.Ext(path), "."))

	info := fmt.Sprintf("Format: %s\nFile Size: %s\nOriginal Size: %dx%d\n\n",
		format, humanSize(path), bounds.Dx(), bounds.Dy())

	return info + renderImage(img, width, height)
}

func renderImage(img image.Image, maxW, maxRows int) string {
	bounds := img.Bounds()
	bw, bh := bounds.Dx(), bounds.Dy()
	if bw == 0 || bh == 0 {
		return ""
	}

	scale := math.Min(float64(maxW) / float64(bw), float64(maxRows * 2) / float64(bh))
	
	targetW := max(2, int(float64(bw) * scale))
	targetH := max(2, int(float64(bh) * scale))
	targetH -= targetH % 2

	var builder strings.Builder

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
