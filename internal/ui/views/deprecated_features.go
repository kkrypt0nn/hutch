package views

import (
	"context"
	"fmt"

	"github.com/gdamore/tcell/v3"
	"github.com/kkrypt0nn/hutch/internal/loader"
	"github.com/kkrypt0nn/hutch/internal/ui/components"
)

type DeprecatedFeatures struct {
	panel   *components.Panel
	message string
}

func NewDeprecatedFeatures() *DeprecatedFeatures {
	panel := components.NewPanel("deprecated features", []components.Column{
		{Name: "name"},
		{Name: "deprecation phase"},
		{Name: "current configuration"},
	})

	panel.SetRowKey(func(row []string) string {
		return fmt.Sprintf("%q", []string{
			row[0], // name
		})
	})

	return &DeprecatedFeatures{
		panel: panel,
	}
}

func (v *DeprecatedFeatures) Title() string {
	return "deprecated features"
}

func (v *DeprecatedFeatures) Panel() *components.Panel {
	return v.panel
}

func (v *DeprecatedFeatures) Load(ctx context.Context, loader loader.Loader) error {
	rows, err := loader.LoadDeprecatedFeatures(ctx)
	if err != nil {
		return err
	}

	if err := v.panel.SetRows(rows); err != nil {
		return err
	}

	return nil
}

func (v *DeprecatedFeatures) SetBounds(x, y, w, h int) {
	v.panel.SetBounds(x, y, w, h)
}

func (v *DeprecatedFeatures) Draw(screen tcell.Screen) {
	v.panel.Draw(screen, true)
}

func (v *DeprecatedFeatures) HandleKey(ctx context.Context, key *tcell.EventKey, loader loader.Loader) (bool, error) {
	return false, nil
}

func (v *DeprecatedFeatures) Keybinds() []Keybind {
	return []Keybind{}
}
