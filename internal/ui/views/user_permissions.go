package views

import (
	"context"
	"fmt"

	"github.com/gdamore/tcell/v3"
	"github.com/kkrypt0nn/hutch/internal/loader"
	"github.com/kkrypt0nn/hutch/internal/ui/components"
	rabbithole "github.com/michaelklishin/rabbit-hole/v3"
)

type UserPermissions struct {
	username string
	panel    *components.Panel

	confirmPopup *components.ConfirmPopup
	inputPopup   *components.InputPopup
}

func NewUserPermissions(username string) *UserPermissions {
	return &UserPermissions{
		username: username,
		panel: components.NewPanel(
			fmt.Sprintf("permissions: %s", username),
			[]components.Column{
				{Name: "virtual host"},
				{Name: "configure regexp"},
				{Name: "write regexp"},
				{Name: "read regexp"},
			},
		),
	}
}

func (v *UserPermissions) Title() string {
	return "user permissions"
}

func (v *UserPermissions) Panel() *components.Panel {
	return v.panel
}

func (v *UserPermissions) Load(ctx context.Context, loader loader.Loader) error {
	rows, err := loader.LoadPermissions(ctx, v.username)
	if err != nil {
		return err
	}

	if err := v.panel.SetRows(rows); err != nil {
		return err
	}

	v.panel.SetRowKey(func(row []string) string {
		return fmt.Sprintf("%q", []string{
			v.username, // username
			row[0],     // virtual host
		})
	})

	return nil
}

func (v *UserPermissions) SetBounds(x, y, w, h int) {
	v.panel.SetBounds(x, y, w, h)
}

func (v *UserPermissions) Draw(screen tcell.Screen) {
	v.panel.Draw(screen, true)

	if v.confirmPopup != nil {
		v.confirmPopup.Draw(screen)
	}

	if v.inputPopup != nil {
		v.inputPopup.Draw(screen)
	}
}

func (v *UserPermissions) HandleKey(ctx context.Context, key *tcell.EventKey, loader loader.Loader) (bool, error) {
	if v.confirmPopup != nil && v.confirmPopup.Visible() {
		closed, confirmed := v.confirmPopup.HandleKey(key)
		if closed {
			v.confirmPopup = nil
			if confirmed {
				return true, v.deleteSelectedPermissions(ctx, loader)
			}
		}
		return true, nil
	}

	if v.inputPopup != nil && v.inputPopup.Visible() {
		closed, confirmed := v.inputPopup.HandleKey(key)
		if confirmed {
			fields := v.inputPopup.Fields()
			v.inputPopup = nil
			if len(fields) == 4 {
				vhost := fields[0].Value
				configure := fields[1].Value
				write := fields[2].Value
				read := fields[3].Value
				if vhost == "" {
					return true, fmt.Errorf("virtual host cannot be empty")
				}
				_, err := loader.RabbitMqClient().UpdatePermissionsIn(
					vhost,
					v.username,
					rabbithole.Permissions{
						Configure: configure,
						Write:     write,
						Read:      read,
					},
				)
				if err != nil {
					return true, err
				}
				return true, v.Load(ctx, loader)
			}
		} else if !closed {
			return false, nil
		}

		return true, nil
	}

	if key.Key() == tcell.KeyCtrlD {
		rows := v.panel.GetSelectedRows()
		if len(rows) == 0 {
			rows = [][]string{v.panel.FocusedRow()}
		}
		v.confirmPopup = components.NewConfirmPopup(
			"clear permissions",
			"Are you sure you want to clear the selected permissions?",
		)
		return true, nil
	}

	if key.Key() == tcell.KeyCtrlA {
		v.inputPopup = components.NewInputPopup(
			"add permissions",
			[]components.InputField{
				{Label: "virtual host"},
				{Label: "configure regexp"},
				{Label: "write regexp"},
				{Label: "read regexp"},
			},
		)
		return true, nil
	}

	return false, nil
}

func (v *UserPermissions) deleteSelectedPermissions(ctx context.Context, loader loader.Loader) error {
	rows := v.panel.GetSelectedRows()
	if len(rows) == 0 {
		rows = [][]string{v.panel.FocusedRow()}
	}

	for _, row := range rows {
		if _, err := loader.RabbitMqClient().ClearPermissionsIn(row[0], v.username); err != nil {
			return err
		}
	}
	v.panel.ClearSelectedRows()

	return v.Load(ctx, loader)
}

func (v *UserPermissions) Keybinds() []Keybind {
	return []Keybind{
		{Key: "<ctrl+a>", Description: "add permissions"},
		{Key: "<ctrl+d>", Description: "clear permissions"},
		{Key: "<esc>", Description: "back"},
	}
}
