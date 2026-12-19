package converter

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Result struct {
	InputPath   string
	OutputPath  string
	InputBytes  int64
	OutputBytes int64
	DeltaPct    float64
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

	img, err := load(srcPath, preset)
	if err != nil {
		return res, err
	}

	srcDir := filepath.Dir(srcPath)
	base := baseNameWithoutExt(srcPath)
	ext := string(preset.Format)

	outputBase := base
	if outDir == srcDir && strings.EqualFold(filepath.Ext(srcPath), "."+ext) {
		outputBase = base + "_converted"
	}

	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return res, fmt.Errorf("failed to create output folder: %w", err)
	}

	outPath := nextAvailablePath(outDir, outputBase, ext)
	out, err := os.Create(outPath)
	if err != nil {
		return res, fmt.Errorf("failed to create output file: %w", err)
	}

	err = encode(out, img, preset)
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
