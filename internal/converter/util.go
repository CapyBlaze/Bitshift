package converter

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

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
