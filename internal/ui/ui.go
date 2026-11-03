package ui

import (
	"context"
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
	"github.com/kkrypt0nn/hutch/internal/loader"
	"github.com/kkrypt0nn/hutch/internal/ui/components"
	"github.com/kkrypt0nn/hutch/internal/ui/views"
)

type UI struct {
	ctx         context.Context
	cancel      context.CancelFunc
	screen      tcell.Screen
	loader      loader.Loader
	currentView views.View
	message     string
}

type loadResult struct {
	view    views.View
	message string
	err     error
}

func NewUI(loader loader.Loader) *UI {
	ctx, cancel := context.WithCancel(context.Background())
	return &UI{
		ctx:         ctx,
		cancel:      cancel,
		loader:      loader,
		currentView: views.NewNodes(),
	}
}

func (ui *UI) Close() {
	ui.cancel()
}

func (ui *UI) Run() error {
	screen, err := tcell.NewScreen()
	if err != nil {
		return err
	}
	if err := screen.Init(); err != nil {
		return err
	}

	ui.screen = screen
	defer screen.Fini()

	ui.loadView()
	ui.draw()

	for {
		select {
		case <-ui.ctx.Done():
			return nil

		case event := <-screen.EventQ():
			switch ev := event.(type) {
			case *tcell.EventResize:
				screen.Sync()

			case *tcell.EventInterrupt:
				if result, ok := ev.Data().(loadResult); ok {
					ui.handleLoadResult(result)
				}

			case *tcell.EventKey:
				if ev.Key() == tcell.KeyCtrlC {
					ui.cancel()
					return nil
				}

				switch ev.Key() {
				case tcell.KeyUp:
					ui.currentView.Panel().Move(-1)
				case tcell.KeyDown:
					ui.currentView.Panel().Move(1)
				case tcell.KeyEnter:
					ui.message = ui.currentView.Panel().SelectedRow()[0]
				case tcell.KeyRune:
					switch ev.Str() {
					case "1":
						ui.currentView = views.NewNodes()
						ui.loadView()
					case "2":
						ui.currentView = views.NewConnections()
						ui.loadView()
					}
				}
			}

			ui.draw()
		}
	}
}

func (ui *UI) loadView() {
	ui.message = fmt.Sprintf("Loading %s...", ui.currentView.Title())
	view := ui.currentView

	go func() {
		err := view.Load(ui.ctx, ui.loader)
		select {
		case <-ui.ctx.Done():
			return
		case ui.screen.EventQ() <- tcell.NewEventInterrupt(loadResult{
			view: view,
			err:  err,
		}):
		}
	}()
}

func (ui *UI) handleLoadResult(result loadResult) {
	if result.err != nil {
		ui.message = fmt.Sprintf("error: %v", result.err)
		return
	}

	ui.message = ""
}

func (ui *UI) draw() {
	ui.screen.Clear()
	ui.layout()
	width, height := ui.screen.Size()
	ui.currentView.Draw(ui.screen, 0, 0, width, height)
	ui.drawStatusBar()
	ui.screen.Show()
}

func (ui *UI) layout() {
	width, height := ui.screen.Size()
	ui.currentView.SetBounds(0, 0, width, max(2, height-1))
}

func (ui *UI) drawStatusBar() {
	width, height := ui.screen.Size()
	if height < 1 {
		return
	}

	style := tcell.StyleDefault.Foreground(color.DarkCyan).Bold(true)
	components.DrawText(ui.screen, 0, height-1, strings.Repeat(" ", width), tcell.StyleDefault)
	components.DrawText(ui.screen, 1, height-1, ui.message, style)
}
