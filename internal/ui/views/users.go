package views

import (
	"context"
	"fmt"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
	"github.com/kkrypt0nn/hutch/internal/loader"
	"github.com/kkrypt0nn/hutch/internal/ui/components"
	rabbithole "github.com/michaelklishin/rabbit-hole/v3"
)

type Users struct {
	panel   *components.Panel
	message string

	confirmPopup *components.ConfirmPopup
	inputPopup   *components.InputPopup
}

func NewUsers() *Users {
	v := &Users{
		panel: components.NewPanel("users", []components.Column{
			{Name: "name"},
			{Name: "tags"},
			{Name: "can access virtual hosts"},
			{Name: "has password"},
		}),
	}

	v.panel.SetCellStyle(func(row, col int, value string) tcell.Style {
		if col == 3 {
			if value == "✓" {
				return tcell.StyleDefault.Foreground(color.Green)
			} else if value == "𐄂" {
				return tcell.StyleDefault.Foreground(color.Red)
			}
		}
		return tcell.StyleDefault.Foreground(color.White)
	})

	v.panel.SetRowKey(func(row []string) string {
		return fmt.Sprintf("%q", []string{
			row[0], // name
		})
	})

	return v
}

func (v *Users) Title() string {
	return "users"
}

func (v *Users) Panel() *components.Panel {
	return v.panel
}

func (v *Users) Load(ctx context.Context, loader loader.Loader) error {
	rows, err := loader.LoadUsers(ctx)
	if err != nil {
		return err
	}

	if err := v.panel.SetRows(rows); err != nil {
		return err
	}

	return nil
}

func (v *Users) SetBounds(x, y, w, h int) {
	v.panel.SetBounds(x, y, w, h)
}

func (v *Users) Draw(screen tcell.Screen) {
	v.panel.Draw(screen, true)

	if v.confirmPopup != nil {
		v.confirmPopup.Draw(screen)
	}

	if v.inputPopup != nil {
		v.inputPopup.Draw(screen)
	}
}

func (v *Users) HandleKey(ctx context.Context, key *tcell.EventKey, loader loader.Loader) (bool, error) {
	if v.confirmPopup != nil && v.confirmPopup.Visible() {
		closed, confirmed := v.confirmPopup.HandleKey(key)
		if closed {
			v.confirmPopup = nil
			if confirmed {
				return true, v.deleteSelectedUsers(ctx, loader)
			}
		}
		return true, nil
	}

	if v.inputPopup != nil && v.inputPopup.Visible() {
		closed, confirmed := v.inputPopup.HandleKey(key)
		if confirmed {
			fields := v.inputPopup.Fields()
			v.inputPopup = nil
			if len(fields) == 3 {
				username := fields[0].Value
				password := fields[1].Value
				password_confirm := fields[2].Value
				if password != password_confirm {
					return true, fmt.Errorf("password confirmation failed")
				}
				if username != "" {
					_, err := loader.RabbitMqClient().PutUser(
						username,
						rabbithole.UserSettings{
							Password: password,
						},
					)
					if err != nil {
						return true, err
					}
					return true, v.Load(ctx, loader)
				}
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
			"delete users",
			"Are you sure you want to delete the selected users?",
		)
		return true, nil
	}

	if key.Key() == tcell.KeyCtrlN {
		v.inputPopup = components.NewInputPopup(
			"create user",
			[]components.InputField{
				{Label: "username"},
				{Label: "password", Secret: true},
				{Label: "password (confirm)", Secret: true},
			},
		)
		return true, nil
	}

	return false, nil
}

func (v *Users) SelectedUsername() string {
	return v.panel.FocusedRow()[0]
}

func (v *Users) deleteSelectedUsers(ctx context.Context, loader loader.Loader) error {
	rows := v.panel.GetSelectedRows()
	if len(rows) == 0 {
		rows = [][]string{v.panel.FocusedRow()}
	}

	for _, row := range rows {
		if _, err := loader.RabbitMqClient().DeleteUser(row[0]); err != nil {
			return err
		}
	}
	v.panel.ClearSelectedRows()

	return v.Load(ctx, loader)
}

func (v *Users) Keybinds() []Keybind {
	return []Keybind{
		{Key: "<ctrl+n>", Description: "new user"},
		{Key: "<enter>", Description: "view permissions"},
		{Key: "<ctrl+d>", Description: "delete"},
	}
}
