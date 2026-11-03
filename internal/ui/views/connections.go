package views

import (
	"context"

	"github.com/gdamore/tcell/v3"
	"github.com/kkrypt0nn/hutch/internal/loader"
	"github.com/kkrypt0nn/hutch/internal/ui/components"
)

type Connections struct {
	panel   *components.Panel
	message string
}

func NewConnections() *Connections {
	return &Connections{
		panel: components.NewPanel("connections", []components.Column{
			{Name: "name"},
			{Name: "user name"},
			{Name: "state"},
			{Name: "ssl/tls"},
			{Name: "protocol"},
			{Name: "channels"},
		}),
	}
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

func (v *Connections) Draw(screen tcell.Screen, x, y, w, h int) {
	v.panel.Draw(screen, true)
}
