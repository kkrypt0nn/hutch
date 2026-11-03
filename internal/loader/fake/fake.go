package fake

import (
	"context"
)

type FakeLoader struct{}

func New() (FakeLoader, error) {
	return FakeLoader{}, nil
}

func (FakeLoader) LoadNodes(ctx context.Context) ([][]string, error) {
	return [][]string{
		{"rabbit@node-1", "1024 / 2829", "1248 / 7262", "2.1 GiB", "120 GiB", "3d 12h", "8"},
		{"rabbit@node-2", "876 / 9282", "1102 / 9282", "1.8 GiB", "118 GiB", "3d 12h", "8"},
		{"rabbit@node-3", "512 / 1728", "843 / 26738", "1.2 GiB", "125 GiB", "1d 8h", "4"},
	}, nil
}

func (FakeLoader) LoadConnections(ctx context.Context) ([][]string, error) {
	return [][]string{
		{"192.168.215.1:39108", "admin", "running", "false", "AMQP 0-9-1", "1"},
		{"192.168.215.1:43822", "admin", "idle", "true", "AMQP 0-9-1", "1"},
	}, nil
}
