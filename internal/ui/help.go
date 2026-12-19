package ui

import (
	"strings"
)

func (m Model) helpView() string {
	text := strings.Join([]string{
		"j / k, up / down     Move",
		"space                Select / unselect (files and folders)",
		"a                    Select / unselect all files",
		"enter                Open folder / Convert selection",
		"backspace, b         Parent folder",
		"tab / shift+tab      Change preset",
		"+ / -                Change quality (JPG, WebP)",
		"o                    Output: same folder / bitshift_out/",
		"v                    Preview: original / after conversion",
		"?                    Toggle this help",
		"q, ctrl+c            Quit",
	}, "\n")

	return titleStyle.Render("BITSHIFT - Help") + "\n\n" + boxStyle.Render(text) + "\n\nPress any key to close\n"
}
