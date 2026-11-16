package views

import (
	"context"

	"github.com/gdamore/tcell/v3"
	"github.com/kkrypt0nn/hutch/internal/loader"
	"github.com/kkrypt0nn/hutch/internal/ui/components"
)

type Exchanges struct {
	panel   *components.Panel
	message string
}

func NewExchanges() *Exchanges {
	return &Exchanges{
		panel: components.NewPanel("exchanges", []components.Column{
			{Name: "virtual host"},
			{Name: "name"},
			{Name: "type"},
			{Name: "features"},
			{Name: "message rate in"},
			{Name: "message rate out"},
		}),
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
}

func (v *Exchanges) HandleKey(ctx context.Context, key *tcell.EventKey, loader loader.Loader) (bool, error) {
	return false, nil
}

func (v *Exchanges) Keybinds() []Keybind {
	return []Keybind{}
}
