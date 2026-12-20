package views

import (
	"context"
	"fmt"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
	"github.com/kkrypt0nn/hutch/internal/loader"
	"github.com/kkrypt0nn/hutch/internal/ui/components"
)

type FeatureFlags struct {
	panel   *components.Panel
	message string
}

func NewFeatureFlags() *FeatureFlags {
	v := &FeatureFlags{
		panel: components.NewPanel("feature flags", []components.Column{
			{Name: "name"},
			{Name: "specificities"},
			{Name: "state"},
			{Name: "description"},
		}),
	}

	v.panel.SetCellStyle(func(row, col int, value string) tcell.Style {
		if col == 2 {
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

func (v *FeatureFlags) Title() string {
	return "feature flags"
}

func (v *FeatureFlags) Panel() *components.Panel {
	return v.panel
}

func (v *FeatureFlags) Load(ctx context.Context, loader loader.Loader) error {
	rows, err := loader.LoadFeatureFlags(ctx)
	if err != nil {
		return err
	}

	if err := v.panel.SetRows(rows); err != nil {
		return err
	}

	return nil
}

func (v *FeatureFlags) SetBounds(x, y, w, h int) {
	v.panel.SetBounds(x, y, w, h)
}

func (v *FeatureFlags) Draw(screen tcell.Screen) {
	v.panel.Draw(screen, true)
}

func (v *FeatureFlags) HandleKey(ctx context.Context, key *tcell.EventKey, loader loader.Loader) (bool, error) {
	return false, nil
}

func (v *FeatureFlags) Keybinds() []Keybind {
	return []Keybind{}
}
