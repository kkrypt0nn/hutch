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

type Channels struct {
	panel   *components.Panel
	message string
}

func NewChannels() *Channels {
	v := &Channels{
		panel: components.NewPanel("channels", []components.Column{
			{Name: "name"},
			{Name: "user name"},
			{Name: "mode"},
			{Name: "state"},
			{Name: "unconfirmed"},
			{Name: "prefetch"},
			{Name: "unacked"},
		}),
	}

	v.panel.SetCellStyle(func(row, col int, value string) tcell.Style {
		if col == 3 {
			switch {
			case strings.Contains(value, "running"):
				return tcell.StyleDefault.Foreground(color.Green)
			case strings.Contains(value, "idle"):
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
			row[1], // user name
			row[2], // mode
		})
	})

	return v
}

func (v *Channels) Title() string {
	return "channels"
}

func (v *Channels) Panel() *components.Panel {
	return v.panel
}

func (v *Channels) Load(ctx context.Context, loader loader.Loader) error {
	rows, err := loader.LoadChannels(ctx)
	if err != nil {
		return err
	}

	if err := v.panel.SetRows(rows); err != nil {
		return err
	}

	return nil
}

func (v *Channels) SetBounds(x, y, w, h int) {
	v.panel.SetBounds(x, y, w, h)
}

func (v *Channels) Draw(screen tcell.Screen) {
	v.panel.Draw(screen, true)
}

func (v *Channels) HandleKey(ctx context.Context, key *tcell.EventKey, loader loader.Loader) (bool, error) {
	return false, nil
}

func (v *Channels) Keybinds() []Keybind {
	return []Keybind{}
}
