package views

import (
	"context"
	"fmt"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
	"github.com/kkrypt0nn/hutch/internal/config"
	"github.com/kkrypt0nn/hutch/internal/loader"
	"github.com/kkrypt0nn/hutch/internal/loader/rabbitmq"
	"github.com/kkrypt0nn/hutch/internal/ui/components"
)

type Clusters struct {
	panel           *components.Panel
	config          *config.Config
	activeCluster   string
	selectedCluster string
	failedClusters  map[string]bool
}

func NewClusters(cfg *config.Config, activeCluster string) *Clusters {
	v := &Clusters{
		panel: components.NewPanel("clusters", []components.Column{
			{Name: "name"},
			{Name: "url"},
			{Name: "username"},
			{Name: "status"},
		}),
		config:        cfg,
		activeCluster: activeCluster,
	}

	v.panel.SetCellStyle(func(row, col int, value string) tcell.Style {
		if col == 3 {
			switch value {
			case "active":
				return tcell.StyleDefault.Foreground(color.Green).Bold(true)
			case "auth failed":
				return tcell.StyleDefault.Foreground(color.Red).Bold(true)
			case "unreachable":
				return tcell.StyleDefault.Foreground(color.Yellow)
			}
		}
		return tcell.StyleDefault.Foreground(color.White)
	})

	return v
}

func (v *Clusters) Title() string {
	return "clusters"
}

func (v *Clusters) Panel() *components.Panel {
	return v.panel
}

func (v *Clusters) Load(ctx context.Context, loader loader.Loader) error {
	var rows [][]string
	v.failedClusters = make(map[string]bool)

	for _, configuredCluster := range v.config.Clusters {
		cluster, err := v.config.GetCluster(configuredCluster.Name)
		if err != nil {
			continue
		}

		status := "available"
		if cluster.Name == v.activeCluster {
			status = "active"
		} else {
			client, err := rabbitmq.New(cluster.URL, cluster.Username, cluster.Password)
			if err == nil {
				err = client.CheckAuthentication(ctx)
			}
			if err != nil {
				if rabbitmq.IsAuthenticationError(err) {
					status = "auth failed"
					v.failedClusters[cluster.Name] = true
				} else {
					status = "unreachable"
				}
			}
		}

		rows = append(rows, []string{
			cluster.Name,
			cluster.URL,
			cluster.Username,
			status,
		})
	}

	return v.panel.SetRows(rows)
}

func (v *Clusters) SetBounds(x, y, w, h int) {
	v.panel.SetBounds(x, y, w, h)
}

func (v *Clusters) Draw(screen tcell.Screen) {
	v.panel.Draw(screen, true)
}

func (v *Clusters) HandleKey(ctx context.Context, key *tcell.EventKey, loader loader.Loader) (bool, error) {
	if key.Key() != tcell.KeyEnter {
		return false, nil
	}

	row := v.panel.FocusedRow()
	if len(row) == 0 {
		return true, nil
	}

	name := row[0]
	if name == v.activeCluster || v.failedClusters[name] {
		return true, nil
	}
	v.selectedCluster = name

	return true, nil
}

func (v *Clusters) TakeSelectedCluster() string {
	selected := v.selectedCluster
	v.selectedCluster = ""
	return selected
}

func (v *Clusters) Keybinds() []Keybind {
	return []Keybind{
		{Key: "<enter>", Description: "use cluster"},
	}
}

func (v *Clusters) String() string {
	return fmt.Sprintf("clusters (%d)", len(v.config.Clusters))
}
