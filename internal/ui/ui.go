package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
	"github.com/kkrypt0nn/hutch/internal/buildinfo"
	"github.com/kkrypt0nn/hutch/internal/config"
	"github.com/kkrypt0nn/hutch/internal/loader"
	"github.com/kkrypt0nn/hutch/internal/loader/rabbitmq"
	"github.com/kkrypt0nn/hutch/internal/ui/components"
	"github.com/kkrypt0nn/hutch/internal/ui/views"
)

type UI struct {
	config        *config.Config
	activeCluster string
	connected     bool

	ctx    context.Context
	cancel context.CancelFunc

	screen      tcell.Screen
	loader      loader.Loader
	viewStack   []views.View
	currentView views.View
	loading     bool

	message       string
	inCommandMode bool
	command       string
}

type loadResult struct {
	view            views.View
	err             error
	checkConnection bool
}

func NewUI(client loader.Loader, cfg *config.Config, activeCluster string) *UI {
	ctx, cancel := context.WithCancel(context.Background())
	return &UI{
		config:        cfg,
		activeCluster: activeCluster,
		ctx:           ctx,
		cancel:        cancel,
		loader:        client,
		currentView:   views.NewNodes(),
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

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ui.ctx.Done():
			return nil

		case <-ticker.C:
			ui.loadView()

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

				if clusters, ok := ui.currentView.(*views.Clusters); ok {
					if selected := clusters.TakeSelectedCluster(); selected != "" {
						if err := ui.switchCluster(selected); err != nil {
							ui.message = fmt.Sprintf("error: %v", err)
						}
					}
				}

				if handled {
					break
				}

				switch ev.Key() {
				case tcell.KeyEscape:
					if len(ui.viewStack) > 0 {
						ui.currentView = ui.viewStack[len(ui.viewStack)-1]
						ui.viewStack = ui.viewStack[:len(ui.viewStack)-1]
						ui.loadView()
					}
				case tcell.KeyUp:
					ui.currentView.Panel().Move(-1)
				case tcell.KeyDown:
					ui.currentView.Panel().Move(1)
				case tcell.KeyRune:
					switch ev.Str() {
					case " ":
						ui.currentView.Panel().ToggleRowSelection()
					case ":":
						ui.inCommandMode = true
						ui.command = ""
					}
				case tcell.KeyEnter:
					if users, ok := ui.currentView.(*views.Users); ok {
						username := users.SelectedUsername()
						if username != "" {
							ui.viewStack = append(ui.viewStack, ui.currentView)
							ui.currentView = views.NewUserPermissions(username)
							ui.loadView()
						}
					}
				}
			}

			ui.draw()
		}
	}
}

func (ui *UI) switchCluster(name string) error {
	cluster, err := ui.config.GetCluster(name)
	if err != nil {
		return err
	}

	client, err := rabbitmq.New(cluster.URL, cluster.Username, cluster.Password)
	if err != nil {
		return err
	}

	ui.loader = client
	ui.activeCluster = name
	ui.connected = false

	ui.currentView = views.NewNodes()
	ui.loadView()

	return nil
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
	case "clusters", "cluster":
		ui.currentView = views.NewClusters(ui.config, ui.activeCluster)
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
	if ui.loading {
		return
	}

	ui.loading = true
	ui.message = fmt.Sprintf("Loading %s...", ui.currentView.Title())
	view := ui.currentView

	_, isClustersView := view.(*views.Clusters)

	go func() {
		err := view.Load(ui.ctx, ui.loader)
		select {
		case <-ui.ctx.Done():
			return
		case ui.screen.EventQ() <- tcell.NewEventInterrupt(loadResult{
			view:            view,
			err:             err,
			checkConnection: !isClustersView,
		}):
		}
	}()
}

func (ui *UI) handleLoadResult(result loadResult) {
	ui.loading = false

	if result.err != nil {
		if result.checkConnection {
			ui.connected = false
		}
		ui.message = fmt.Sprintf("error: %v", result.err)
		return
	}

	if result.checkConnection {
		ui.connected = true
	}
	ui.message = ""
}

func (ui *UI) draw() {
	ui.screen.Clear()

	width, height := ui.screen.Size()
	headerHeight := ui.headerHeight()
	statusHeight := 1

	ui.drawHeader()

	y := headerHeight
	if ui.inCommandMode {
		ui.drawCommandRectangle()
		y += 3
	}

	ui.currentView.SetBounds(0, y, width, max(2, height-y-statusHeight))
	ui.currentView.Draw(ui.screen)

	ui.drawStatusBar()

	ui.screen.Show()
}

func (ui *UI) headerHeight() int {
	keybindRows := (len(ui.currentView.Keybinds()) + 2) / 3
	return max(3, keybindRows+2)
}

func (ui *UI) drawHeader() {
	width, _ := ui.screen.Size()

	ui.drawTitle()
	ui.drawKeybinds(width)
	ui.drawHeaderSeparator(width)
}

func (ui *UI) drawTitle() {
	style := tcell.StyleDefault.Foreground(color.Orange).Bold(true)
	subtitleStyle := tcell.StyleDefault.Foreground(color.Gray)
	clusterColor := color.Red
	if ui.connected {
		clusterColor = color.Green
	}
	clusterStyle := tcell.StyleDefault.Foreground(clusterColor).Bold(true)

	components.DrawText(ui.screen, 1, 0, fmt.Sprintf("%s %s", buildinfo.ApplicationName, buildinfo.Version), style)
	components.DrawText(ui.screen, 1, 1, fmt.Sprintf("● %s", ui.activeCluster), clusterStyle)
	components.DrawText(ui.screen, 4+len([]rune(ui.activeCluster)), 1, "(refresh: 5s)", subtitleStyle)
}

func (ui *UI) drawKeybinds(width int) {
	keybinds := ui.currentView.Keybinds()
	keyStyle := tcell.StyleDefault.Foreground(color.White).Bold(true)
	descStyle := tcell.StyleDefault.Foreground(color.Gray)

	for row := 0; row < ui.headerHeight()-1; row++ {
		start := row * 3
		end := min(start+3, len(keybinds))
		if start >= len(keybinds) {
			break
		}
		ui.drawKeybindRow(width, row, keybinds[start:end], keyStyle, descStyle)
	}
}

func (ui *UI) drawKeybindRow(width int, row int, keybinds []views.Keybind, keyStyle tcell.Style, descStyle tcell.Style) {
	x := width + 2

	for i := len(keybinds) - 1; i >= 0; i-- {
		keybind := keybinds[i]

		keyWidth := len([]rune(keybind.Key))
		descWidth := len([]rune(keybind.Description))
		itemWidth := keyWidth + descWidth + 4

		x -= itemWidth
		if x < 9 {
			break
		}

		components.DrawText(ui.screen, x, row, keybind.Key, keyStyle)
		components.DrawText(ui.screen, x+keyWidth, row, fmt.Sprintf(" %s", keybind.Description), descStyle)
	}
}

func (ui *UI) drawHeaderSeparator(width int) {
	style := tcell.StyleDefault.Foreground(color.DarkGray)
	components.DrawText(ui.screen, 0, ui.headerHeight()-1, strings.Repeat("─", width), style)
}

func (ui *UI) drawStatusBar() {
	width, height := ui.screen.Size()
	if height < 1 {
		return
	}

	backgroundStyle := tcell.StyleDefault
	messageStyle := tcell.StyleDefault.Foreground(color.DarkCyan).Bold(true)

	components.DrawText(ui.screen, 0, height-1, strings.Repeat(" ", width), backgroundStyle)
	components.DrawText(ui.screen, 1, height-1, ui.message, messageStyle)
}

func (ui *UI) drawCommandRectangle() {
	width, _ := ui.screen.Size()
	if width < 3 {
		return
	}

	y := ui.headerHeight()

	borderStyle := tcell.StyleDefault.Foreground(color.Orange)
	textStyle := tcell.StyleDefault.Foreground(color.DarkOrange)

	for x := 1; x < width-1; x++ {
		ui.screen.SetContent(x, y, '─', nil, borderStyle)
		ui.screen.SetContent(x, y+2, '─', nil, borderStyle)
	}

	ui.screen.SetContent(0, y, '┌', nil, borderStyle)
	ui.screen.SetContent(width-1, y, '┐', nil, borderStyle)
	ui.screen.SetContent(0, y+2, '└', nil, borderStyle)
	ui.screen.SetContent(width-1, y+2, '┘', nil, borderStyle)

	ui.screen.SetContent(0, y+1, '│', nil, borderStyle)
	ui.screen.SetContent(width-1, y+1, '│', nil, borderStyle)

	components.DrawText(ui.screen, 2, y+1, fmt.Sprintf("🐇  > %s█", ui.command), textStyle)
}
