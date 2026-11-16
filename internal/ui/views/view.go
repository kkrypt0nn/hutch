package views

import (
	"context"

	"github.com/gdamore/tcell/v3"
	"github.com/kkrypt0nn/hutch/internal/loader"
	"github.com/kkrypt0nn/hutch/internal/ui/components"
)

type Keybind struct {
	Key         string
	Description string
}

type View interface {
	Title() string
	Panel() *components.Panel
	Load(ctx context.Context, loader loader.Loader) error
	SetBounds(x, y, w, h int)
	Draw(screen tcell.Screen)
	HandleKey(ctx context.Context, key *tcell.EventKey, loader loader.Loader) (bool, error)
	Keybinds() []Keybind
}
