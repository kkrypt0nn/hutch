package ui

import (
	"context"
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
	"github.com/kkrypt0nn/hutch/internal/loader"
)

type UI struct {
	ctx      context.Context
	cancel   context.CancelFunc
	screen   tcell.Screen
	loader   loader.Loader
	panel    *Panel
	message  string
	resource string
}

type loadResult struct {
	resource string
	rows     [][]string
	err      error
}

func NewUI(loader loader.Loader) *UI {
	ctx, cancel := context.WithCancel(context.Background())
	return &UI{
		ctx:      ctx,
		cancel:   cancel,
		loader:   loader,
		resource: "nodes",
		panel:    newPanel("nodes", getColumns()),
		message:  "",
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

	ui.loadResource("nodes")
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
					ui.panel.Move(-1)
				case tcell.KeyDown:
					ui.panel.Move(1)
				case tcell.KeyEnter:
					selected := ui.panel.Selected()
					ui.message = ui.panel.rows[selected][0]
				}
			}

			ui.draw()
		}
	}
}

func (ui *UI) loadResource(name string) {
	ui.resource = name
	ui.panel.title = strings.ToLower(name)
	ui.panel.columns = getColumns()
	ui.panel.SetRows(nil)
	ui.message = fmt.Sprintf("Loading %s...", name)

	go func() {
		// for now just nodes, will obviously add others later
		rows, err := ui.loader.LoadNodes(ui.ctx)
		select {
		case <-ui.ctx.Done():
			return
		case ui.screen.EventQ() <- tcell.NewEventInterrupt(loadResult{
			resource: name,
			rows:     rows,
			err:      err,
		}):
		}
	}()
}

func (ui *UI) handleLoadResult(result loadResult) {
	if result.err != nil {
		ui.message = fmt.Sprintf("error: %v", result.err)
		return
	}

	ui.panel.SetRows(result.rows)
	ui.message = ""
}

func (ui *UI) draw() {
	ui.screen.Clear()
	ui.layout()
	ui.panel.Draw(ui.screen, true)
	ui.drawStatusBar()
	ui.screen.Show()
}

func (ui *UI) layout() {
	width, height := ui.screen.Size()
	panelHeight := max(2, height-1)
	ui.panel.SetBounds(0, 0, width, panelHeight)
}

func (ui *UI) drawStatusBar() {
	width, height := ui.screen.Size()
	if height < 1 {
		return
	}

	style := tcell.StyleDefault.Foreground(color.DarkCyan).Bold(true)
	drawText(ui.screen, 0, height-1, strings.Repeat(" ", width), tcell.StyleDefault)
	drawText(ui.screen, 1, height-1, ui.message, style)
}
