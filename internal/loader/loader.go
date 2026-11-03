package loader

import "context"

// for now just nodes, will obviously add others later
type Loader interface {
	LoadNodes(ctx context.Context) ([][]string, error)
	LoadConnections(ctx context.Context) ([][]string, error)
}
