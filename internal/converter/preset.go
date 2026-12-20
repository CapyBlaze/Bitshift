package converter

import (
	"fmt"
	"slices"
	"strings"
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
	return p.Format == FormatJPG || p.Format == FormatWEBP || p.Format == FormatAVIF
}

var DefaultPresets = []Preset{
	// Simple presets
	{Key: "to-jpg", Name: "To JPG", Format: FormatJPG, Quality: 90},
	{Key: "to-png", Name: "To PNG", Format: FormatPNG},
	{Key: "to-webp", Name: "To WEBP", Format: FormatWEBP, Quality: 85},
	{Key: "to-gif", Name: "To GIF", Format: FormatGIF},
	{Key: "to-bmp", Name: "To BMP", Format: FormatBMP},
	{Key: "to-tiff", Name: "To TIFF", Format: FormatTIFF},
	{Key: "to-ico", Name: "To ICO", Format: FormatICO, Sizes: []int{16, 32, 48, 64, 128, 256}},
	{Key: "to-avif", Name: "To AVIF", Format: FormatAVIF, Quality: 60},

	// Other presets
	{Key: "jpg-1920", Name: "JPG max 1920px", Format: FormatJPG, Quality: 80, MaxDim: 1920},
	{Key: "jpg-1080", Name: "JPG max 1080px", Format: FormatJPG, Quality: 80, MaxDim: 1080},
	{Key: "jpg-1024", Name: "JPG max 1024px", Format: FormatJPG, Quality: 80, MaxDim: 1024},
	{Key: "webp-1920", Name: "Webp max 1920px", Format: FormatWEBP, Quality: 80, MaxDim: 1920},
	{Key: "png-1080", Name: "PNG max 1080px", Format: FormatPNG, MaxDim: 1080},
	{Key: "avif-1920", Name: "AVIF max 1920px", Format: FormatAVIF, Quality: 55, MaxDim: 1920},
	{Key: "thumb", Name: "Thumbnail 256px", Format: FormatJPG, Quality: 75, MaxDim: 256},
}

const CustomKey = "custom"

func (p Preset) IsCustom() bool {
	return p.Key == CustomKey
}

var CustomFormats = []Format{FormatJPG, FormatPNG, FormatWEBP, FormatAVIF, FormatGIF, FormatBMP, FormatTIFF, FormatICO}
var IcoSizes = []int{16, 32, 48, 64, 128, 256}

func NewCustomPreset() Preset {
	return Preset{Key: CustomKey, Name: "Custom", Format: FormatJPG, Quality: 85, Sizes: []int{16, 32, 48}}
}

func AllPresets() []Preset {
	return append(slices.Clone(DefaultPresets), NewCustomPreset())
}

func (p Preset) Summary() string {
	parts := []string{strings.ToUpper(string(p.Format))}

	if p.HasQuality() {
		parts = append(parts, fmt.Sprintf("Quality %d", p.Quality))
	}

	switch {
	case p.Format == FormatICO:
		sizes := make([]string, 0, len(p.Sizes))
		for _, s := range p.Sizes {
			sizes = append(sizes, fmt.Sprint(s))
		}

		parts = append(parts, "sizes " + strings.Join(sizes, ", "))
	
	case p.MaxDim > 0:
		parts = append(parts, fmt.Sprintf("max %dpx", p.MaxDim))
	
	default:
		parts = append(parts, "original size")
	}

	return strings.Join(parts, " · ")
}
