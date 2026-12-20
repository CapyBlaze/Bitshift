package converter

type Preset struct {
	Key     string
	Name    string
	Format  Format
	Quality int
	Sizes   []int
	MaxDim  int
}

func (p Preset) HasQuality() bool {
	return p.Format == FormatJPG || p.Format == FormatWEBP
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

	// Other presets
	{Key: "jpg-1920", Name: "JPG max 1920px", Format: FormatJPG, Quality: 80, MaxDim: 1920},
	{Key: "jpg-1080", Name: "JPG max 1080px", Format: FormatJPG, Quality: 80, MaxDim: 1080},
	{Key: "jpg-1024", Name: "JPG max 1024px", Format: FormatJPG, Quality: 80, MaxDim: 1024},
	{Key: "webp-1920", Name: "Webp max 1920px", Format: FormatWEBP, Quality: 80, MaxDim: 1920},
	{Key: "png-1080", Name: "PNG max 1080px", Format: FormatPNG, MaxDim: 1080},
	{Key: "thumb", Name: "Thumbnail 256px", Format: FormatJPG, Quality: 75, MaxDim: 256},
}
