package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/CapyBlaze/Bitshift/internal/converter"
)

type cliOptions struct {
	preset    string
	format    string
	quality   int
	maxSize   int
	icoSizes  string
	out       string
	recursive bool
	list      bool
	paths     []string
}

func (o cliOptions) headless() bool {
	return o.preset != "" || o.format != "" || o.list
}

func parseFlags() cliOptions {
	var o cliOptions

	flag.StringVar(&o.preset, "preset", "", "preset key, e.g. to-webp (see -list-presets)")
	flag.StringVar(&o.format, "format", "", "your own settings: jpg, png, webp, avif, gif, bmp, tiff, ico")
	flag.IntVar(&o.quality, "quality", 0, "quality 5-100 (jpg, webp, avif only)")
	flag.IntVar(&o.maxSize, "max-size", 0, "max width/height in pixel (not for ico)")
	flag.StringVar(&o.icoSizes, "ico-sizes", "", "ico sizes, e.g. 16,32,48 (ico only)")
	flag.StringVar(&o.out, "out", "", "output folder (default: next to each source file)")
	flag.BoolVar(&o.recursive, "r", false, "also convert images in sub-folders")
	flag.BoolVar(&o.recursive, "recursive", false, "same as -r")
	flag.BoolVar(&o.list, "list-presets", false, "print the available presets and exit")

	flag.Usage = func() {
		fmt.Fprint(os.Stderr, `Bitshift - terminal image converter

Usage:
  bitshift [folder]                         open the interactive interface
  bitshift --preset KEY [options] PATH...   convert without interface
  bitshift --format FMT [options] PATH...   convert with your own settings

Options:
`)

		flag.PrintDefaults()
		fmt.Fprint(os.Stderr, `
Examples:
  bitshift --preset to-webp --quality 80 ./photos
  bitshift --format jpg --quality 65 --max-size 1080 -r ./photos
  bitshift --format ico --ico-sizes 16,32,48 logo.png		
  bitshift --preset thumb --out ./thumbnails ./photos
`)
	}

	flag.Parse()
	o.paths = flag.Args()

	return o
}

func buildPreset(o cliOptions) (converter.Preset, error) {
	var p converter.Preset

	switch {
	case o.preset != "" && o.format != "":
		return p, errors.New("use either -preset or -format, not both")
		
	case o.preset != "":
		i := slices.IndexFunc(converter.DefaultPresets, func(c converter.Preset) bool {
			return c.Key == o.preset
		})

		if i < 0 {
			return p, fmt.Errorf("preset %q not found (see -list-presets)", o.preset)
		}

		p = converter.DefaultPresets[i]
	
	default:
		f, err := parseFormat(o.format)
		if err != nil {
			return p, err
		}

		p = converter.NewCustomPreset()
		p.Format = f

		if f == converter.FormatAVIF {
			p.Quality = 60
		}
	}

	if o.quality != 0 {
		if !p.HasQuality() {
			return p, fmt.Errorf("-quality does not apply to %s", strings.ToUpper(string(p.Format)))
		}

		if o.quality < 5 || o.quality > 100 {
			return p, fmt.Errorf("-quality must be between 5 and 100")
		}

		p.Quality = o.quality
	}

	if o.maxSize != 0 {
		if p.Format == converter.FormatICO {
			return p, fmt.Errorf("-max-size does not apply to ICO")
		}

		if o.maxSize < 0 {
			return p, fmt.Errorf("-max-size must be a positive integer")
		}

		p.MaxDim = o.maxSize
	}

	if o.icoSizes != "" {
		if p.Format != converter.FormatICO {
			return p, fmt.Errorf("-ico-sizes only applies to ICO")
		}

		sizes, err := parseSizes(o.icoSizes)
		if err != nil {
			return p, err
		}

		p.Sizes = sizes
	}

	return p, nil
}

func parseFormat(s string) (converter.Format, error) {
	switch strings.ToLower(strings.TrimPrefix(s, ".")) {
	case "jpeg":
		s = "jpg"
	case "tif":
		s = "tiff"
	}

	f := converter.Format(strings.ToLower(strings.TrimPrefix(s, ".")))
	if !slices.Contains(converter.CustomFormats, f) {
		return "", fmt.Errorf("unknown format %q (jpg, png, webp, avif, gif, bmp, tiff, ico)", s)
	}

	return f, nil
}

func parseSizes(s string) ([]int, error) {
	var sizes []int

	for _, part := range strings.Split(s, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil || n < 1 || n > 256 {
			return nil, fmt.Errorf("invalid ICO size %q (use 1-256, e.g. 16,32,48)", part)
		}

		if !slices.Contains(sizes, n) {
			sizes = append(sizes, n)
		}
	}

	slices.Sort(sizes)

	return sizes, nil
}

func collectFiles(paths []string, recursive bool) ([]string, error) {
	var files []string

	for _, p := range paths {
		info, err := os.Stat(p)
		if err != nil {
			return nil, err
		}

		if info.IsDir() {
			files = append(files, converter.CollectImages(p, recursive)...)	
		}

		if !converter.IsSupportedImage(p) {
			return nil, fmt.Errorf("%s: unsupported file type", p)
		}

		files = append(files, p)
	}

	return files, nil
}

func printPresets() {
	fmt.Printf("%-12s %-22s %s\n", "KEY", "NAME", "SETTINGS")

	for _, p := range converter.DefaultPresets {
		fmt.Printf("%-12s %-22s %s\n", p.Key, p.Name, p.Summary())
	}

	fmt.Println("\nOr use -format with -quality, -max-size, -ico-sizes for your own settings.")
}

func runCLI(o cliOptions) int {
	if o.list {
		printPresets()
		return 0
	}

	preset, err := buildPreset(o)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		return 2
	}

	if len(o.paths) == 0 {
		o.paths = []string{"."}
	}

	files, err := collectFiles(o.paths, o.recursive)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		return 2
	}

	if len(files) == 0 {
		fmt.Fprintln(os.Stderr, "Erros: no images found")
		return 1
	}

	fmt.Printf("%s - %d file(s)\n", preset.Summary(), len(files))

	var (
		mu            sync.Mutex
		wg            sync.WaitGroup
		done, failed  int
		sumIn, sumOut int64
		sem           = make(chan struct{}, max(2, runtime.NumCPU()))
	)

	for _, src := range files {
		outDir := o.out
		if outDir == "" {
			outDir = filepath.Dir(src)
		}

		wg.Add(1)
		sem <- struct{}{}

		go func(src, outDir string) {
			defer func() { <-sem; wg.Done() }()

			res, err := converter.ConvertFile(src, outDir, preset)

			mu.Lock()
			defer mu.Unlock()

			done++
			if err != nil {
				failed++
				fmt.Fprintf(os.Stderr, "[%d/%d] FAILED %s: %v\n", done, len(files), src, err)
				return 
			}

			sumIn += res.InputBytes
			sumOut += res.OutputBytes

			fmt.Printf("[%d/%d] %s -> %s (%s -> %s, %+.0f%%)\n", 
				done, len(files), filepath.Base(src), filepath.Base(res.OutputPath), 
				converter.FormatBytes(res.InputBytes), converter.FormatBytes(res.OutputBytes), res.DeltaPct)
		}(src, outDir)
	}

	wg.Wait()

	pct := 0.0
	if sumIn > 0 {
		pct = float64(sumIn - sumOut) / float64(sumIn) * 100
	}

	fmt.Printf("\n%d converted, %d failed: %s -> %s (%+.0f%%)\n", 
		done - failed, failed, converter.FormatBytes(sumIn), converter.FormatBytes(sumOut), pct)

	if failed > 0 {
		return 1
	}

	return 0
}
