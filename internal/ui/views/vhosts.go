package views

import (
	"context"
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
	"github.com/kkrypt0nn/hutch/internal/loader"
	"github.com/kkrypt0nn/hutch/internal/ui/components"
)

type Vhosts struct {
	panel   *components.Panel
	message string
}

func NewVhosts() *Vhosts {
	v := &Vhosts{
		panel: components.NewPanel("vhosts", []components.Column{
			{Name: "name"},
			{Name: "users"},
			{Name: "state"},
			{Name: "ready"},
			{Name: "unacked"},
			{Name: "total"},
			{Name: "from client"},
			{Name: "to client"},
			{Name: "publish"},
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

	v.panel.SetRowKey(func(row []string) string {
		return fmt.Sprintf("%q", []string{
			row[0], // name
		})
	})

	return v
}

func (v *Vhosts) Title() string {
	return "vhosts"
}

func (v *Vhosts) Panel() *components.Panel {
	return v.panel
}

func (v *Vhosts) Load(ctx context.Context, loader loader.Loader) error {
	rows, err := loader.LoadVhosts(ctx)
	if err != nil {
		return err
	}

	if err := v.panel.SetRows(rows); err != nil {
		return err
	}

	return nil
}

func (v *Vhosts) SetBounds(x, y, w, h int) {
	v.panel.SetBounds(x, y, w, h)
}

func (v *Vhosts) Draw(screen tcell.Screen) {
	v.panel.Draw(screen, true)
}

func (v *Vhosts) HandleKey(ctx context.Context, key *tcell.EventKey, loader loader.Loader) (bool, error) {
	return false, nil
}

func (v *Vhosts) Keybinds() []Keybind {
	return []Keybind{}
}
