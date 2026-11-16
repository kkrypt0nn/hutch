package views

import (
	"context"

	"github.com/gdamore/tcell/v3"
	"github.com/kkrypt0nn/hutch/internal/loader"
	"github.com/kkrypt0nn/hutch/internal/ui/components"
)

type Nodes struct {
	panel   *components.Panel
	message string
}

func NewNodes() *Nodes {
	return &Nodes{
		panel: components.NewPanel("nodes", []components.Column{
			{Name: "name"},
			{Name: "file descriptors"},
			{Name: "erlang processes"},
			{Name: "memory"},
			{Name: "disk space"},
			{Name: "uptime"},
			{Name: "cores"},
		}),
	}
}

func (v *Nodes) Title() string {
	return "nodes"
}

func (v *Nodes) Panel() *components.Panel {
	return v.panel
}

func (v *Nodes) Load(ctx context.Context, loader loader.Loader) error {
	rows, err := loader.LoadNodes(ctx)
	if err != nil {
		return err
	}

	if err := v.panel.SetRows(rows); err != nil {
		return err
	}

	return nil
}

func (v *Nodes) SetBounds(x, y, w, h int) {
	v.panel.SetBounds(x, y, w, h)
}

func (v *Nodes) Draw(screen tcell.Screen) {
	v.panel.Draw(screen, true)
}

func (v *Nodes) HandleKey(ctx context.Context, key *tcell.EventKey, loader loader.Loader) (bool, error) {
	return false, nil
}

func (v *Nodes) Keybinds() []Keybind {
	return []Keybind{}
}
