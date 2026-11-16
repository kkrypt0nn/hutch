package views

import (
	"context"
	"strings"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
	"github.com/kkrypt0nn/hutch/internal/loader"
	"github.com/kkrypt0nn/hutch/internal/ui/components"
)

type Connections struct {
	panel   *components.Panel
	message string
}

func NewConnections() *Connections {
	v := &Connections{
		panel: components.NewPanel("connections", []components.Column{
			{Name: "name"},
			{Name: "user name"},
			{Name: "state"},
			{Name: "ssl/tls"},
			{Name: "protocol"},
			{Name: "channels"},
		}),
	}

	v.panel.SetCellStyle(func(row, col int, value string) tcell.Style {
		if col == 2 {
			switch {
			case strings.Contains(value, "running"):
				return tcell.StyleDefault.Foreground(color.Green)
			case strings.Contains(strings.ToLower(value), "idle"):
				return tcell.StyleDefault.Foreground(color.Orange)
			default:
				return tcell.StyleDefault.Foreground(color.Red)
			}
		}
		return tcell.StyleDefault.Foreground(color.White)
	})

	return v
}

func (v *Connections) Title() string {
	return "connections"
}

func (v *Connections) Panel() *components.Panel {
	return v.panel
}

func (v *Connections) Load(ctx context.Context, loader loader.Loader) error {
	rows, err := loader.LoadConnections(ctx)
	if err != nil {
		return err
	}

	if err := v.panel.SetRows(rows); err != nil {
		return err
	}

	return nil
}

func (v *Connections) SetBounds(x, y, w, h int) {
	v.panel.SetBounds(x, y, w, h)
}

func (v *Connections) Draw(screen tcell.Screen) {
	v.panel.Draw(screen, true)
}

func (v *Connections) HandleKey(ctx context.Context, key *tcell.EventKey, loader loader.Loader) (bool, error) {
	return false, nil
}

func (v *Connections) Keybinds() []Keybind {
	return []Keybind{}
}
