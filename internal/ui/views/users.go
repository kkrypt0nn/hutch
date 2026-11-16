package views

import (
	"context"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
	"github.com/kkrypt0nn/hutch/internal/loader"
	"github.com/kkrypt0nn/hutch/internal/ui/components"
)

type Users struct {
	panel   *components.Panel
	message string
}

func NewUsers() *Users {
	v := &Users{
		panel: components.NewPanel("users", []components.Column{
			{Name: "name"},
			{Name: "tags"},
			{Name: "can access virtual hosts"},
			{Name: "has password"},
		}),
	}

	v.panel.SetCellStyle(func(row, col int, value string) tcell.Style {
		if col == 3 {
			if value == "✓" {
				return tcell.StyleDefault.Foreground(color.Green)
			} else if value == "𐄂" {
				return tcell.StyleDefault.Foreground(color.Red)
			}
		}
		return tcell.StyleDefault.Foreground(color.White)
	})

	return v
}

func (v *Users) Title() string {
	return "users"
}

func (v *Users) Panel() *components.Panel {
	return v.panel
}

func (v *Users) Load(ctx context.Context, loader loader.Loader) error {
	rows, err := loader.LoadUsers(ctx)
	if err != nil {
		return err
	}

	if err := v.panel.SetRows(rows); err != nil {
		return err
	}

	return nil
}

func (v *Users) SetBounds(x, y, w, h int) {
	v.panel.SetBounds(x, y, w, h)
}

func (v *Users) Draw(screen tcell.Screen) {
	v.panel.Draw(screen, true)
}

func (v *Users) HandleKey(ctx context.Context, key *tcell.EventKey, loader loader.Loader) (bool, error) {
	return false, nil
}

func (v *Users) Keybinds() []Keybind {
	return []Keybind{}
}
