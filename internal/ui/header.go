package ui

import (
	"fmt"
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func rainbow(s string, offset int) string {
	runes := []rune(s)

	var b strings.Builder
	for i, r := range runes {
		hue := math.Mod(float64(i) / float64(len(runes)) * 360 + float64(offset), 360)
		b.WriteString(lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color(hueToHex(hue))).
			Render(string(r)))
	}

	return b.String()
}

func hueToHex(h float64) string {
	x := 1 - math.Abs(math.Mod(h / 60, 2) - 1)

	var r, g, b float64

	switch {
	case h < 60:
		r, g, b = 1, x, 0
	case h < 120:
		r, g, b = x, 1, 0
	case h < 180:
		r, g, b = 0, 1, x
	case h < 240:
		r, g, b = 0, x, 1
	case h < 300:
		r, g, b = x, 0, 1
	default:
		r, g, b = 1, 0, x
	}

	return fmt.Sprintf("#%02x%02x%02x", int(r * 255), int(g * 255), int(b * 255))
}

func truncateLeft(s string, maxLen int) string {
	r := []rune(s)
	if len(r) <= maxLen {
		return s
	}

	if maxLen <= 3 {
		return "..."
	}

	return "..." + string(r[len(r) - maxLen + 3:])
}
