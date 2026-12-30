package views

import (
	"context"
	"fmt"

	"github.com/gdamore/tcell/v3"
	"github.com/kkrypt0nn/hutch/internal/loader"
	"github.com/kkrypt0nn/hutch/internal/ui/components"
)

type Exchanges struct {
	panel   *components.Panel
	message string

	confirmPopup *components.ConfirmPopup
}

func NewExchanges() *Exchanges {
	panel := components.NewPanel("exchanges", []components.Column{
		{Name: "virtual host"},
		{Name: "name"},
		{Name: "type"},
		{Name: "features"},
		{Name: "message rate in"},
		{Name: "message rate out"},
	})

	panel.SetRowKey(func(row []string) string {
		return fmt.Sprintf("%q", []string{
			row[0], // virtual host
			row[1], // name
		})
	})

	return &Exchanges{
		panel: panel,
	}
}

func (v *Exchanges) Title() string {
	return "exchanges"
}

func (v *Exchanges) Panel() *components.Panel {
	return v.panel
}

func (v *Exchanges) Load(ctx context.Context, loader loader.Loader) error {
	rows, err := loader.LoadExchanges(ctx)
	if err != nil {
		return err
	}

	if err := v.panel.SetRows(rows); err != nil {
		return err
	}

	return nil
}

func (v *Exchanges) SetBounds(x, y, w, h int) {
	v.panel.SetBounds(x, y, w, h)
}

func (v *Exchanges) Draw(screen tcell.Screen) {
	v.panel.Draw(screen, true)

	if v.confirmPopup != nil {
		v.confirmPopup.Draw(screen)
	}
}

func (v *Exchanges) HandleKey(ctx context.Context, key *tcell.EventKey, loader loader.Loader) (bool, error) {
	if v.confirmPopup != nil && v.confirmPopup.Visible() {
		closed, confirmed := v.confirmPopup.HandleKey(key)
		if closed {
			v.confirmPopup = nil
			if confirmed {
				return true, v.deleteSelectedExchanges(ctx, loader)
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
			"delete exchanges",
			"Are you sure you want to delete the selected exchanges?",
		)
		return true, nil
	}

	return false, nil
}

func (v *Exchanges) deleteSelectedExchanges(ctx context.Context, loader loader.Loader) error {
	rows := v.panel.GetSelectedRows()
	if len(rows) == 0 {
		rows = [][]string{v.panel.FocusedRow()}
	}

	for _, row := range rows {
		if _, err := loader.RabbitMqClient().DeleteExchange(row[0], row[1]); err != nil {
			return err
		}
	}
	v.panel.ClearSelectedRows()

	return v.Load(ctx, loader)
}

func (v *Exchanges) Keybinds() []Keybind {
	return []Keybind{
		{Key: "<ctrl+d>", Description: "delete"},
	}
}
