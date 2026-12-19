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
	{
		Key:     "web",
		Name:    "JPG Web",
		Format:  FormatJPG,
		Quality: 85,
	},
	{
		Key:     "1920",
		Name:    "JPG 1920px",
		Format:  FormatJPG,
		Quality: 80,
		MaxDim:  1920,
	},
	{
		Key:     "thumb",
		Name:    "Miniature 256px",
		Format:  FormatJPG,
		Quality: 75,
		MaxDim:  256,
	},
	{
		Key:    "png",
		Name:   "PNG Lossless",
		Format: FormatPNG,
	},
	{
		Key:    "png1080",
		Name:   "PNG 1080px",
		Format: FormatPNG,
		MaxDim: 1080,
	},
	{
		Key:    "ico",
		Name:   "Favicon ICO",
		Format: FormatICO,
		Sizes:  []int{16, 32, 48, 64, 128, 256},
	},
	{
		Key:     "webp",
		Name:    "WebP",
		Format:  FormatWEBP,
		Quality: 80,
	},
	{
		Key:    "bmp",
		Name:   "BMP",
		Format: FormatBMP,
	},
	{
		Key:    "tiff",
		Name:   "TIFF",
		Format: FormatTIFF,
	},
	{
		Key:    "gif",
		Name:   "GIF",
		Format: FormatGIF,
	},
}
