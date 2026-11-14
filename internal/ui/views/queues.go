package views

import (
	"context"

	"github.com/gdamore/tcell/v3"
	"github.com/kkrypt0nn/hutch/internal/loader"
	"github.com/kkrypt0nn/hutch/internal/ui/components"
)

type Queues struct {
	panel   *components.Panel
	message string
}

func NewQueues() *Queues {
	return &Queues{
		panel: components.NewPanel("queues", []components.Column{
			{Name: "virtual host"},
			{Name: "name"},
			{Name: "type"},
			{Name: "features"},
			{Name: "state"},
			{Name: "ready"},
			{Name: "unacked"},
			{Name: "total"},
			{Name: "incoming"},
			{Name: "deliver/get"},
			{Name: "ack"},
		}),
	}
}

func (v *Queues) Title() string {
	return "nodes"
}

func (v *Queues) Panel() *components.Panel {
	return v.panel
}

func (v *Queues) Load(ctx context.Context, loader loader.Loader) error {
	rows, err := loader.LoadQueues(ctx)
	if err != nil {
		return err
	}

	if err := v.panel.SetRows(rows); err != nil {
		return err
	}

	return nil
}

func (v *Queues) SetBounds(x, y, w, h int) {
	v.panel.SetBounds(x, y, w, h)
}

func (v *Queues) Draw(screen tcell.Screen) {
	v.panel.Draw(screen, true)
}
