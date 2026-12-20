package ui

import (
	"fmt"
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	gradFrom = [3]float64{232, 69, 159} // rgb(232, 69, 159)
	gradTo   = [3]float64{244, 200, 224} // rgb(244, 200, 224)
)

func gradient(s string, offset int) string {
	runes := []rune(s)

	var b strings.Builder
	for i, r := range runes {
		t := float64(i) / float64(len(runes)) - float64(offset) / 100
		t -= math.Floor(t)
		t = 1 - math.Abs(2 * t - 1)

		c := func(k int) int {
			return int(gradFrom[k] + (gradTo[k] - gradFrom[k]) * t)
		}

		hex := fmt.Sprintf("#%02x%02x%02x", c(0), c(1), c(2))

		b.WriteString(lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color(hex)).
			Render(string(r)))
	}

	return b.String()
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
