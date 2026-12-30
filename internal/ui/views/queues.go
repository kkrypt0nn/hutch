package views

import (
	"context"
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
	"github.com/kkrypt0nn/hutch/internal/loader"
	"github.com/kkrypt0nn/hutch/internal/ui/components"
	rabbithole "github.com/michaelklishin/rabbit-hole/v3"
)

type QueuePendingAction int

const (
	ActionDelete QueuePendingAction = iota
	ActionPurge
)

type Queues struct {
	panel   *components.Panel
	message string

	shovelEnabled bool
	pendingAction QueuePendingAction

	confirmPopup *components.ConfirmPopup
	inputPopup   *components.InputPopup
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

	v.panel.SetRowKey(func(row []string) string {
		return fmt.Sprintf("%q", []string{
			row[0], // virtual host
			row[1], // name
		})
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
	shovelEnabled, err := loader.ShovelEnabled(ctx)
	if err != nil {
		return err
	}
	v.shovelEnabled = shovelEnabled

	rows, err := loader.LoadQueues(ctx)
	if err != nil {
		return err
	}

	return v.panel.SetRows(rows)
}

func (v *Queues) SetBounds(x, y, w, h int) {
	v.panel.SetBounds(x, y, w, h)
}

func (v *Queues) Draw(screen tcell.Screen) {
	v.panel.Draw(screen, true)

	if v.confirmPopup != nil {
		v.confirmPopup.Draw(screen)
	}

	if v.inputPopup != nil {
		v.inputPopup.Draw(screen)
	}
}

func (v *Queues) HandleKey(ctx context.Context, key *tcell.EventKey, loader loader.Loader) (bool, error) {
	if v.confirmPopup != nil && v.confirmPopup.Visible() {
		closed, confirmed := v.confirmPopup.HandleKey(key)
		if closed {
			v.confirmPopup = nil
			if confirmed {
				switch v.pendingAction {
				case ActionDelete:
					return true, v.deleteSelectedQueues(ctx, loader)
				case ActionPurge:
					return true, v.purgeSelectedQueues(ctx, loader)
				}
			}
		}
		return true, nil
	}

	if v.inputPopup != nil && v.inputPopup.Visible() {
		closed, confirmed := v.inputPopup.HandleKey(key)
		if confirmed {
			fields := v.inputPopup.Fields()
			v.inputPopup = nil

			if len(fields) == 2 {
				// Create queue
				vhost := fields[0].Value
				queueName := fields[1].Value
				if vhost != "" && queueName != "" {
					_, err := loader.RabbitMqClient().DeclareQueue(
						vhost,
						queueName,
						rabbithole.QueueSettings{Durable: true},
					)
					if err != nil {
						return true, err
					}
					return true, v.Load(ctx, loader)
				}
			} else if len(fields) == 1 {
				// Move messages
				destination := fields[0].Value
				if destination == "" {
					return true, nil
				}

				rows := v.panel.GetSelectedRows()
				if len(rows) == 0 {
					rows = [][]string{v.panel.FocusedRow()}
				}
				for _, row := range rows {
					vhost := row[0]
					sourceQueue := row[1]
					if err := loader.MoveMessages(ctx, vhost, sourceQueue, destination); err != nil {
						return true, err
					}
				}
			}
		} else if !closed {
			return false, nil
		}
		return true, nil
	}

	if key.Key() == tcell.KeyCtrlD {
		v.pendingAction = ActionDelete
		v.confirmPopup = components.NewConfirmPopup(
			"delete queues",
			"Are you sure you want to delete the selected queues?",
		)
		return true, nil
	}

	if key.Key() == tcell.KeyCtrlP {
		v.pendingAction = ActionPurge
		v.confirmPopup = components.NewConfirmPopup(
			"purge queues",
			"Are you sure you want to purge the selected queues?",
		)
		return true, nil
	}

	if key.Key() == tcell.KeyCtrlN {
		v.inputPopup = components.NewInputPopup(
			"create queue",
			[]components.InputField{
				{Label: "vhost"},
				{Label: "queue name"},
			},
		)
		return true, nil
	}

	if key.Key() == tcell.KeyCtrlT && v.shovelEnabled {
		v.inputPopup = components.NewInputPopup(
			"move messages",
			[]components.InputField{
				{Label: "destination queue"},
			},
		)
		return true, nil
	}

	return false, nil
}

func (v *Queues) deleteSelectedQueues(ctx context.Context, loader loader.Loader) error {
	rows := v.panel.GetSelectedRows()
	if len(rows) == 0 {
		rows = [][]string{v.panel.FocusedRow()}
	}

	for _, row := range rows {
		if _, err := loader.RabbitMqClient().DeleteQueue(row[0], row[1], rabbithole.QueueDeleteOptions{}); err != nil {
			return err
		}
	}
	v.panel.ClearSelectedRows()

	return v.Load(ctx, loader)
}

func (v *Queues) purgeSelectedQueues(ctx context.Context, loader loader.Loader) error {
	rows := v.panel.GetSelectedRows()
	if len(rows) == 0 {
		rows = [][]string{v.panel.FocusedRow()}
	}

	for _, row := range rows {
		if _, err := loader.RabbitMqClient().PurgeQueue(row[0], row[1]); err != nil {
			return err
		}
	}
	v.panel.ClearSelectedRows()

	return v.Load(ctx, loader)
}

func (v *Queues) Keybinds() []Keybind {
	keybinds := []Keybind{
		{Key: "ctrl+n", Description: "new queue"},
		{Key: "ctrl+p", Description: "purge queue"},
		{Key: "ctrl+d", Description: "delete"},
	}

	if v.shovelEnabled {
		keybinds = append(keybinds,
			Keybind{Key: "<ctrl+t>", Description: "move messages"},
		)
	}

	return keybinds
}
