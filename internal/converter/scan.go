package converter

import (
	"io/fs"
	"path/filepath"
	"strings"
)

func IsSupportedImage(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".jpg", ".jpeg", ".png", ".gif", ".ico", ".webp", ".bmp", ".tif", ".tiff", ".heic", ".heif", ".avif":
		return true
	default:
		return false
	}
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
