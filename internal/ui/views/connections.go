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

type Connections struct {
	panel   *components.Panel
	message string

	connectionNames []string

	confirmPopup *components.ConfirmPopup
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

	v.panel.SetRowKey(func(row []string) string {
		return fmt.Sprintf("%q", []string{
			row[0], // name
			row[1], // user name
			row[3], // ssl/tls
			row[4], // protocol
		})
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
	rows, names, err := loader.LoadConnections(ctx)
	if err != nil {
		return err
	}

	v.connectionNames = names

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

	if v.confirmPopup != nil {
		v.confirmPopup.Draw(screen)
	}
}

func (v *Connections) HandleKey(ctx context.Context, key *tcell.EventKey, loader loader.Loader) (bool, error) {
	if v.confirmPopup != nil && v.confirmPopup.Visible() {
		closed, confirmed := v.confirmPopup.HandleKey(key)
		if closed {
			v.confirmPopup = nil
			if confirmed {
				return true, v.forceDisconnect(ctx, loader)
			}
		}
		return true, nil
	}

	if key.Key() == tcell.KeyCtrlD {
		rows := v.panel.GetSelectedRows()
		if len(rows) == 0 {
			rows = [][]string{v.panel.FocusedRow()}
		}
		v.confirmPopup = components.NewConfirmPopup(
			"force disconnect connections",
			"Are you sure you want to force disconnect the selected connections?",
		)
		return true, nil
	}

	return false, nil
}

func (v *Connections) forceDisconnect(ctx context.Context, loader loader.Loader) error {
	indices := v.panel.GetSelectedRowIndices()
	if len(indices) == 0 {
		indices = []int{v.panel.FocusedRowIndex()}
	}

	for _, index := range indices {
		if _, err := loader.RabbitMqClient().CloseConnection(v.connectionNames[index]); err != nil {
			return err
		}
	}
	v.panel.ClearSelectedRows()

	return v.Load(ctx, loader)
}

func (v *Connections) Keybinds() []Keybind {
	return []Keybind{
		{Key: "<ctrl+d>", Description: "force disconnect"},
	}
}
