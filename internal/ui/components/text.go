package components

import (
	"strings"
	"unicode/utf8"

	"github.com/gdamore/tcell/v3"
)

func DrawText(screen tcell.Screen, x, y int, text string, style tcell.Style) {
	width, height := screen.Size()
	if y < 0 || y >= height {
		return
	}

	for _, r := range text {
		if x >= 0 && x < width {
			screen.SetContent(x, y, r, nil, style)
		}
		x++
	}
}

func drawClipped(screen tcell.Screen, x, y int, value string, maxWidth int, style tcell.Style) {
	if maxWidth <= 0 {
		return
	}

	value = strings.NewReplacer(
		"\n", " ",
		"\r", " ",
		"\t", " ",
	).Replace(value)

	used := 0

	for len(value) > 0 {
		r, size := utf8.DecodeRuneInString(value)
		if size == 0 {
			break
		}
		value = value[size:]

		if used+1 > maxWidth {
			break
		}

		screen.SetContent(x+used, y, r, nil, style)
		used++
	}

	for i := used; i < maxWidth; i++ {
		screen.SetContent(x+i, y, ' ', nil, style)
	}
}
