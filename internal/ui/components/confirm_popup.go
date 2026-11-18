package components

import (
	"fmt"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

type ConfirmPopup struct {
	title   string
	message string
	visible bool
}

func NewConfirmPopup(title, message string) *ConfirmPopup {
	return &ConfirmPopup{
		title:   title,
		message: message,
		visible: true,
	}
}

func (p *ConfirmPopup) Visible() bool {
	return p.visible
}

func (p *ConfirmPopup) Close() {
	p.visible = false
}

func (p *ConfirmPopup) HandleKey(key *tcell.EventKey) (bool, bool) {
	if !p.visible {
		return false, false
	}

	switch key.Key() {
	case tcell.KeyEnter:
		p.Close()
		return true, true

	case tcell.KeyEscape:
		p.Close()
		return true, false
	}

	return false, false
}

func (p *ConfirmPopup) Draw(screen tcell.Screen) {
	if !p.visible {
		return
	}

	screenWidth, screenHeight := screen.Size()
	width := min(screenWidth-4, max(40, len([]rune(p.message))+4))
	height := 6
	if width < 10 || screenHeight < height {
		return
	}

	x := (screenWidth - width) / 2
	y := (screenHeight - height) / 2

	borderStyle := tcell.StyleDefault.Foreground(color.Orange)
	titleStyle := tcell.StyleDefault.Foreground(color.White).Bold(true)
	messageStyle := tcell.StyleDefault.Foreground(color.White)
	hintStyle := tcell.StyleDefault.Foreground(color.Gray)
	backgroundStyle := tcell.StyleDefault.Background(color.Reset)

	for py := y; py < y+height; py++ {
		for px := x; px < x+width; px++ {
			screen.SetContent(px, py, ' ', nil, backgroundStyle)
		}
	}

	for px := x; px < x+width; px++ {
		screen.SetContent(px, y, '─', nil, borderStyle)
		screen.SetContent(px, y+height-1, '─', nil, borderStyle)
	}

	for py := y; py < y+height; py++ {
		screen.SetContent(x, py, '│', nil, borderStyle)
		screen.SetContent(x+width-1, py, '│', nil, borderStyle)
	}

	screen.SetContent(x, y, '┌', nil, borderStyle)
	screen.SetContent(x+width-1, y, '┐', nil, borderStyle)
	screen.SetContent(x, y+height-1, '└', nil, borderStyle)
	screen.SetContent(x+width-1, y+height-1, '┘', nil, borderStyle)

	DrawText(screen, x+2, y, fmt.Sprintf(" %s ", p.title), titleStyle)
	DrawText(screen, x+2, y+2, string(p.message), messageStyle)

	hint := "Enter: confirm / Esc: cancel"
	DrawText(screen, x+(width-len(hint))/2, y+4, hint, hintStyle)
}
