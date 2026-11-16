package views

import (
	"context"

	"github.com/gdamore/tcell/v3"
	"github.com/kkrypt0nn/hutch/internal/loader"
	"github.com/kkrypt0nn/hutch/internal/ui/components"
)

type Policies struct {
	panel   *components.Panel
	message string
}

func NewPolicies() *Policies {
	return &Policies{
		panel: components.NewPanel("policies", []components.Column{
			{Name: "virtual host"},
			{Name: "name"},
			{Name: "pattern"},
			{Name: "apply to"},
			{Name: "priority"},
		}),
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
