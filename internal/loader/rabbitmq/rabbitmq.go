package rabbitmq

import (
	"context"
	"fmt"
	"strconv"

	"github.com/dustin/go-humanize"
	"github.com/kkrypt0nn/hutch/internal/helpers"
	rabbithole "github.com/michaelklishin/rabbit-hole/v3"
)

type Loader struct {
	client *rabbithole.Client
}

func New(url, username, password string) (*Loader, error) {
	client, err := rabbithole.NewClient(url, username, password)
	if err != nil {
		return nil, err
	}
	return &Loader{client: client}, nil
}

func (l *Loader) LoadNodes(ctx context.Context) ([][]string, error) {
	nodes, err := l.client.ListNodes()
	if err != nil {
		return nil, err
	}

	rows := make([][]string, 0, len(nodes))
	for _, node := range nodes {
		rows = append(rows, []string{
			node.Name,
			fmt.Sprintf("%d / %d", node.FdUsed, node.FdTotal),
			fmt.Sprintf("%d / %d", node.ProcUsed, node.ProcTotal),
			fmt.Sprint(humanize.IBytes(uint64(node.MemUsed))),
			fmt.Sprint(humanize.IBytes(uint64(node.DiskFree))),
			fmt.Sprint(helpers.FormatUptime(node.Uptime)),
			fmt.Sprint(node.Processors),
		})
	}

	return rows, nil
}

func (l *Loader) LoadConnections(ctx context.Context) ([][]string, error) {
	// TODO: Use PagedListConnectionsWithParameters
	connections, err := l.client.ListConnections()
	if err != nil {
		return nil, err
	}

	rows := make([][]string, 0, len(connections))
	for _, connection := range connections {
		rows = append(rows, []string{
			connection.Host,
			connection.User,
			connection.State,
			strconv.FormatBool(connection.UsesTLS),
			connection.Protocol,
			strconv.Itoa(connection.Channels),
		})
	}

	return rows, nil
}
