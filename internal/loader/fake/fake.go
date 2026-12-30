package fake

import (
	"context"

	rabbithole "github.com/michaelklishin/rabbit-hole/v3"
)

type FakeLoader struct{}

func New() (FakeLoader, error) {
	return FakeLoader{}, nil
}

func (FakeLoader) RabbitMqClient() *rabbithole.Client {
	return nil
}

func (FakeLoader) CheckAuthentication(ctx context.Context) error {
	return nil
}

func (FakeLoader) LoadNodes(ctx context.Context) ([][]string, error) {
	return [][]string{
		{"rabbit@node-1", "1024 / 2829", "1248 / 7262", "2.1 GiB", "120 GiB", "3d 12h", "8"},
		{"rabbit@node-2", "876 / 9282", "1102 / 9282", "1.8 GiB", "118 GiB", "3d 12h", "8"},
		{"rabbit@node-3", "512 / 1728", "843 / 26738", "1.2 GiB", "125 GiB", "1d 8h", "4"},
	}, nil
}

func (FakeLoader) LoadConnections(ctx context.Context) ([][]string, []string, error) {
	return [][]string{
		{"192.168.215.1:39108", "admin", "running", "false", "AMQP 0-9-1", "1"},
		{"192.168.215.1:43822", "admin", "idle", "true", "AMQP 0-9-1", "1"},
	}, nil, nil
}

func (FakeLoader) LoadChannels(ctx context.Context) ([][]string, error) {
	return [][]string{
		{"192.168.215.1:39108", "admin", "confirm", "idle (1m)", "0", "0", "0"},
		{"192.168.215.1:43822", "admin", "", "running", "3", "5", "0"},
	}, nil
}

func (FakeLoader) LoadExchanges(ctx context.Context) ([][]string, error) {
	return [][]string{
		{"/", "(AMQP default)", "direct", "D", "0.00/s", "0.00/s"},
		{"/", "amq.direct", "direct", "D", "", ""},
		{"/", "amq.fanout", "fanout", "D", "", ""},
		{"/", "amq.headers", "headers", "D", "", ""},
		{"/", "amq.match", "headers", "D", "", ""},
		{"/", "amq.rabbitmq.log", "topic", "D / I", "", ""},
		{"/", "amq.rabbitmq.trace", "topic", "D / I", "", ""},
		{"/", "amq.topic", "topic", "D", "", ""},
	}, nil
}

func (FakeLoader) LoadQueues(ctx context.Context) ([][]string, error) {
	return [][]string{
		{"/", "test_queue", "classic", "D", "running", "88", "10", "98", "0.00/s", "0.00/s", "0.00/s"},
	}, nil
}

func (FakeLoader) LoadUsers(ctx context.Context) ([][]string, error) {
	return [][]string{
		{"admin", "administrator", "/", "✓"},
		{"guest", "", "/", "𐄂"},
	}, nil
}

func (FakeLoader) LoadPermissions(ctx context.Context, username string) ([][]string, error) {
	switch username {
	case "admin":
		return [][]string{
			{"/", ".*", ".*", ".*"},
			{"test-vhost", ".*", ".*", ".*"},
		}, nil
	case "guest":
		return [][]string{
			{"/", "^test_.*", ".*", "^test_.*"},
		}, nil
	default:
		return [][]string{}, nil
	}
}

func (FakeLoader) LoadVhosts(ctx context.Context) ([][]string, error) {
	return [][]string{
		{"/", "admin", "running", "150", "0", "150", "0 B/s", "0 B/s", "0.00/s", "0.00/s"},
	}, nil
}

func (FakeLoader) LoadFeatureFlags(ctx context.Context) ([][]string, error) {
	return [][]string{
		{"rabbitmq_4.3.0", "", "✓", "Allows rolling upgrades to 4.3.x"},
		{"rabbitmq_4.4.0", "", "𐄂", "Allows rolling upgrades to 4.4.x"},
		{"tie_binding_to_dest_with_keep_while_cond", "", "𐄂", "Use keep_while condition to tie a binding record lifetime to its destination record in Khepri"},
	}, nil
}

func (FakeLoader) LoadDeprecatedFeatures(ctx context.Context) ([][]string, error) {
	return [][]string{
		{"queue_master_locator", "Denied by default", "denied"},
		{"global_qos", "Denied by default", "denied"},
		{"management_metrics_collection", "Permitted by default", "permitted"},
	}, nil
}

func (FakeLoader) LoadPolicies(ctx context.Context) ([][]string, error) {
	return [][]string{
		{"/", "test", "pat", "queues", "0"},
		{"/", "other-test", "pat", "quorum_queues", "0"},
	}, nil
}

func (FakeLoader) ShovelEnabled(ctx context.Context) (bool, error) {
	return true, nil
}

func (FakeLoader) MoveMessages(ctx context.Context, vhost string, sourceQueue string, destinationQueue string) error {
	return nil
}
