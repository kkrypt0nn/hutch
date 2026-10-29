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
		{"rabbit@node-1", "1024", "1248", "2.1 GiB", "120 GiB", "3d 12h", "8"},
		{"rabbit@node-2", "876", "1102", "1.8 GiB", "118 GiB", "3d 12h", "8"},
		{"rabbit@node-3", "512", "843", "1.2 GiB", "125 GiB", "1d 8h", "4"},
	}, nil
}
