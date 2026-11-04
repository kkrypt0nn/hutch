package views

import (
	"context"

	"github.com/gdamore/tcell/v3"
	"github.com/kkrypt0nn/hutch/internal/loader"
	"github.com/kkrypt0nn/hutch/internal/ui/components"
)

type Channels struct {
	panel   *components.Panel
	message string
}

func NewChannels() *Channels {
	return &Channels{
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

func (v *Channels) Draw(screen tcell.Screen, x, y, w, h int) {
	v.panel.Draw(screen, true)
}
