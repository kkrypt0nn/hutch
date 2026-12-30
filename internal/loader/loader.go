package loader

import (
	"context"

	rabbithole "github.com/michaelklishin/rabbit-hole/v3"
)

type Loader interface {
	// Management
	RabbitMqClient() *rabbithole.Client

	// Base
	CheckAuthentication(ctx context.Context) error
	LoadNodes(ctx context.Context) ([][]string, error)
	LoadConnections(ctx context.Context) ([][]string, []string, error)
	LoadChannels(ctx context.Context) ([][]string, error)
	LoadExchanges(ctx context.Context) ([][]string, error)
	LoadQueues(ctx context.Context) ([][]string, error)

	// Admin
	LoadUsers(ctx context.Context) ([][]string, error)
	LoadPermissions(ctx context.Context, username string) ([][]string, error)
	LoadVhosts(ctx context.Context) ([][]string, error)
	LoadFeatureFlags(ctx context.Context) ([][]string, error)
	LoadDeprecatedFeatures(ctx context.Context) ([][]string, error)
	LoadPolicies(ctx context.Context) ([][]string, error)

	// Shovel Plugin
	ShovelEnabled(ctx context.Context) (bool, error)
	MoveMessages(ctx context.Context, vhost string, sourceQueue string, destinationQueue string) error
}
