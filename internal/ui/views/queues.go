package views

import (
	"context"
	"strings"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
	"github.com/kkrypt0nn/hutch/internal/loader"
	"github.com/kkrypt0nn/hutch/internal/ui/components"
	rabbithole "github.com/michaelklishin/rabbit-hole/v3"
)

type Queues struct {
	panel   *components.Panel
	message string
}

func NewQueues() *Queues {
	v := &Queues{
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

	v.panel.SetCellStyle(func(row, col int, value string) tcell.Style {
		if col == 4 {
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

	return v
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

func (v *Queues) HandleKey(ctx context.Context, key *tcell.EventKey, loader loader.Loader) (bool, error) {
	if key.Key() == tcell.KeyCtrlD {
		row := v.panel.SelectedRow()
		if _, err := loader.RabbitMqClient().DeleteQueue(row[0], row[1], rabbithole.QueueDeleteOptions{}); err != nil {
			return true, err
		}

		return true, v.Load(ctx, loader)
	}

	return false, nil
}
