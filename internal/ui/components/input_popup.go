package components

import (
	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

type InputField struct {
	Label string
	Value string
}

type InputPopup struct {
	title     string
	fields    []InputField
	focused   int
	visible   bool
	maxFields int
}

func NewInputPopup(title string, fields []InputField, maxFields int) *InputPopup {
	return &InputPopup{
		title:     title,
		fields:    fields,
		visible:   true,
		maxFields: maxFields,
	}
}

func (p *InputPopup) Visible() bool {
	return p.visible
}

func (p *InputPopup) Close() {
	p.visible = false
}

func (p *InputPopup) Fields() []InputField {
	return p.fields
}

func (p *InputPopup) AddField(field InputField) {
	if p.maxFields > 0 && len(p.fields) >= p.maxFields {
		return
	}

	p.fields = append(p.fields, field)
	p.focused = len(p.fields) - 1
}

func (p *InputPopup) HandleKey(key *tcell.EventKey) (bool, bool) {
	if !p.visible {
		return false, false
	}

	switch key.Key() {
	case tcell.KeyEscape:
		p.Close()
		return true, false

	case tcell.KeyEnter:
		p.Close()
		return true, true

	case tcell.KeyTab:
		if len(p.fields) > 0 {
			p.focused = (p.focused + 1) % len(p.fields)
		}
		return true, false

	case tcell.KeyBackspace, tcell.KeyBackspace2:
		if len(p.fields) > 0 && len(p.fields[p.focused].Value) > 0 {
			value := []rune(p.fields[p.focused].Value)
			p.fields[p.focused].Value = string(value[:len(value)-1])
		}
		return true, false

	case tcell.KeyRune:
		if len(p.fields) > 0 {
			p.fields[p.focused].Value += key.Str()
		}
		return true, false
	}

	return false, false
}

func (p *InputPopup) Draw(screen tcell.Screen) {
	if !p.visible {
		return
	}

	screenWidth, screenHeight := screen.Size()
	width := min(screenWidth-4, 60)
	height := len(p.fields) + 5
	if width < 20 || screenHeight < height {
		return
	}

	x := (screenWidth - width) / 2
	y := (screenHeight - height) / 2

	borderStyle := tcell.StyleDefault.Foreground(color.Orange)
	titleStyle := tcell.StyleDefault.Foreground(color.White).Bold(true)
	labelStyle := tcell.StyleDefault.Foreground(color.Gray)
	inputStyle := tcell.StyleDefault.Foreground(color.White)
	hintStyle := tcell.StyleDefault.Foreground(color.Gray)

	for py := y; py < y+height; py++ {
		for px := x; px < x+width; px++ {
			screen.SetContent(px, py, ' ', nil, tcell.StyleDefault)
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

	DrawText(screen, x+2, y, " "+p.title+" ", titleStyle)

	for i, field := range p.fields {
		row := y + 2 + i

		label := field.Label + ": "
		DrawText(screen, x+2, row, label, labelStyle)

		value := field.Value
		if i == p.focused {
			value += "█"
		}

		DrawText(screen, x+2+len([]rune(label)), row, value, inputStyle)
	}

	hint := "Tab: next / Enter: submit / Esc: cancel"
	DrawText(screen, x+(width-len(hint))/2, y+height-2, hint, hintStyle)
}
