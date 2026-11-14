package views

import (
	"context"

	"github.com/gdamore/tcell/v3"
	"github.com/kkrypt0nn/hutch/internal/loader"
	"github.com/kkrypt0nn/hutch/internal/ui/components"
)

type Vhosts struct {
	panel   *components.Panel
	message string
}

func NewVhosts() *Vhosts {
	return &Vhosts{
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
