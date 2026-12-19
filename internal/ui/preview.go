package ui

import (
	"fmt"
	"image"
	"os"
	"strings"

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
	origW, origH := bounds.Dx(), bounds.Dy()

	info := fmt.Sprintf("Format: %s, File Size: %s, Original Size: %dx%d\n", strings.ToUpper(format), humanSize(path), origW, origH)

	targetW, targetH := width, height * 2
	if targetW < 8 {
		targetW = 8
	}

	if targetH < 4 {
		targetH = 4
	}

	dst := image.NewRGBA(image.Rect(0, 0, targetW, targetH))
	draw.NearestNeighbor.Scale(dst, dst.Bounds(), img, bounds, draw.Over, nil)

	var b strings.Builder
	b.WriteString(info)

	for y := 0; y < targetH - 1; y += 2 {
		for x := 0; x < targetW; x++ {
			top := dst.RGBAAt(x, y)
			bottom := dst.RGBAAt(x, y + 1)

			fg := fmt.Sprintf("\x1b[38;2;%d;%d;%dm", top.R, top.G, top.B)
			bg := fmt.Sprintf("\x1b[48;2;%d;%d;%dm", bottom.R, bottom.G, bottom.B)

			cell := lipgloss.NewStyle().
				Foreground(lipgloss.Color(fg)).
				Background(lipgloss.Color(bg)).
				Render("▀")
			b.WriteString(cell)
		}

		b.WriteString("\n")
	}

	return strings.TrimRight(b.String(), "\n")
}

func humanSize(path string) string {
	info, err := os.Stat(path)
	if err != nil {
		return "N/A"
	}

	size := float64(info.Size())
	units := []string{"o", "Ko", "Mo", "Go", "To"}
	i := 0

	for size >= 1024 && i < len(units) - 1 {
		size /= 1024
		i++
	}

	if i == 0 {
		return fmt.Sprintf("%d %s", int(size), units[i])
	}

	return fmt.Sprintf("%.2f %s", size, units[i])
}