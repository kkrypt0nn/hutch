package views

import (
	"context"
	"fmt"

	"github.com/gdamore/tcell/v3"
	"github.com/kkrypt0nn/hutch/internal/loader"
	"github.com/kkrypt0nn/hutch/internal/ui/components"
)

type Policies struct {
	panel   *components.Panel
	message string
}

func NewPolicies() *Policies {
	panel := components.NewPanel("policies", []components.Column{
		{Name: "virtual host"},
		{Name: "name"},
		{Name: "pattern"},
		{Name: "apply to"},
		{Name: "priority"},
	})

	panel.SetRowKey(func(row []string) string {
		return fmt.Sprintf("%q", []string{
			row[0], // virtual host
			row[1], // name
		})
	})

	return &Policies{
		panel: panel,
	}
}

func (v *Policies) Title() string {
	return "policies"
}

func (v *Policies) Panel() *components.Panel {
	return v.panel
}

func (v *Policies) Load(ctx context.Context, loader loader.Loader) error {
	rows, err := loader.LoadPolicies(ctx)
	if err != nil {
		return err
	}

	if err := v.panel.SetRows(rows); err != nil {
		return err
	}

	return nil
}

func (v *Policies) SetBounds(x, y, w, h int) {
	v.panel.SetBounds(x, y, w, h)
}

func (v *Policies) Draw(screen tcell.Screen) {
	v.panel.Draw(screen, true)
}

func (v *Policies) HandleKey(ctx context.Context, key *tcell.EventKey, loader loader.Loader) (bool, error) {
	return false, nil
}

func (v *Policies) Keybinds() []Keybind {
	return []Keybind{}
}
