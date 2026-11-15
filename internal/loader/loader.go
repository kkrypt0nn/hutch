package loader

import "context"

type Loader interface {
	// Base
	LoadNodes(ctx context.Context) ([][]string, error)
	LoadConnections(ctx context.Context) ([][]string, error)
	LoadChannels(ctx context.Context) ([][]string, error)
	LoadExchanges(ctx context.Context) ([][]string, error)
	LoadQueues(ctx context.Context) ([][]string, error)

	// Admin
	LoadUsers(ctx context.Context) ([][]string, error)
	LoadVhosts(ctx context.Context) ([][]string, error)
	LoadFeatureFlags(ctx context.Context) ([][]string, error)
	LoadDeprecatedFeatures(ctx context.Context) ([][]string, error)
	LoadPolicies(ctx context.Context) ([][]string, error)
}
