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
	ctx           context.Context
	cancel        context.CancelFunc
	screen        tcell.Screen
	loader        loader.Loader
	currentView   views.View
	message       string
	inCommandMode bool
	command       string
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

				if ui.inCommandMode {
					ui.handleCommandInput(ev)
					break
				}

				handled, err := ui.currentView.HandleKey(ui.ctx, ev, ui.loader)
				if err != nil {
					ui.message = fmt.Sprintf("error: %v", err)
				}
				if handled {
					break
				}

				switch ev.Key() {
				case tcell.KeyUp:
					ui.currentView.Panel().Move(-1)
				case tcell.KeyDown:
					ui.currentView.Panel().Move(1)
				case tcell.KeyEnter:
					ui.message = ui.currentView.Panel().FocusedRow()[0]
				case tcell.KeyRune:
					switch ev.Str() {
					case " ":
						ui.currentView.Panel().ToggleRowSelection()
					case ":":
						ui.inCommandMode = true
						ui.command = ""
					}
				}
			}

			ui.draw()
		}
	}
}

func (ui *UI) handleCommandInput(ev *tcell.EventKey) {
	switch ev.Key() {
	case tcell.KeyEscape:
		ui.command = ""
		ui.inCommandMode = false
	case tcell.KeyEnter:
		ui.executeCommand()
	case tcell.KeyRune:
		ui.command += ev.Str()
	case tcell.KeyBackspace:
		command := ui.command
		if len(command) > 0 {
			ui.command = string(command[:len(command)-1])
		}
	}
}

func (ui *UI) executeCommand() {
	switch ui.command {
	case "channels", "chan":
		ui.currentView = views.NewChannels()
		ui.loadView()
	case "connections", "conn":
		ui.currentView = views.NewConnections()
		ui.loadView()
	case "deprecated", "deprecatedfeatures", "d":
		ui.currentView = views.NewDeprecatedFeatures()
		ui.loadView()
	case "exchanges", "ex", "e":
		ui.currentView = views.NewExchanges()
		ui.loadView()
	case "feat", "features", "featureflags", "f":
		ui.currentView = views.NewFeatureFlags()
		ui.loadView()
	case "nodes", "n":
		ui.currentView = views.NewNodes()
		ui.loadView()
	case "policies", "p":
		ui.currentView = views.NewPolicies()
		ui.loadView()
	case "queues", "q":
		ui.currentView = views.NewQueues()
		ui.loadView()
	case "users", "u":
		ui.currentView = views.NewUsers()
		ui.loadView()
	case "vhosts", "v":
		ui.currentView = views.NewVhosts()
		ui.loadView()
	default:
		ui.message = fmt.Sprintf("command '%s' not found", ui.command)
	}
	ui.command = ""
	ui.inCommandMode = false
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

	if ui.inCommandMode {
		ui.drawCommandRectangle()
	}
	ui.currentView.Draw(ui.screen)
	ui.drawStatusBar()

	ui.screen.Show()
}

func (ui *UI) layout() {
	width, height := ui.screen.Size()
	y := 0
	panelHeight := height - 1

	if ui.inCommandMode {
		y = 3
		panelHeight -= y
	}

	ui.currentView.SetBounds(0, y, width, max(2, panelHeight))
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

func (ui *UI) drawCommandRectangle() {
	width, _ := ui.screen.Size()
	if width < 3 {
		return
	}

	borderStyle := tcell.StyleDefault.Foreground(color.Orange)
	textStyle := tcell.StyleDefault.Foreground(color.DarkOrange)

	for x := 1; x < width-1; x++ {
		ui.screen.SetContent(x, 0, '─', nil, borderStyle)
		ui.screen.SetContent(x, 2, '─', nil, borderStyle)
	}

	ui.screen.SetContent(0, 0, '┌', nil, borderStyle)
	ui.screen.SetContent(width-1, 0, '┐', nil, borderStyle)
	ui.screen.SetContent(0, 2, '└', nil, borderStyle)
	ui.screen.SetContent(width-1, 2, '┘', nil, borderStyle)

	ui.screen.SetContent(0, 1, '│', nil, borderStyle)
	ui.screen.SetContent(width-1, 1, '│', nil, borderStyle)

	components.DrawText(ui.screen, 2, 1, fmt.Sprintf("> %s█", ui.command), textStyle)
}
