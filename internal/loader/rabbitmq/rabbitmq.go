package rabbitmq

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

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

func (l *Loader) RabbitMqClient() *rabbithole.Client {
	return l.client
}

func (l *Loader) CheckAuthentication(ctx context.Context) error {
	l.client.SetTimeout(5 * time.Second)
	_, err := l.client.ListNodes()
	return err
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

func (l *Loader) LoadConnections(ctx context.Context) ([][]string, []string, error) {
	// TODO: Use PagedListConnectionsWithParameters
	connections, err := l.client.ListConnections()
	if err != nil {
		return nil, nil, err
	}

	rows := make([][]string, 0, len(connections))
	names := make([]string, 0, len(connections))

	for _, connection := range connections {
		rows = append(rows, []string{
			connection.Host,
			connection.User,
			connection.State,
			strconv.FormatBool(connection.UsesTLS),
			connection.Protocol,
			strconv.Itoa(connection.Channels),
		})
		names = append(names, connection.Name)
	}

	return rows, names, nil
}

func (l *Loader) LoadChannels(ctx context.Context) ([][]string, error) {
	channels, err := l.client.ListChannels()
	if err != nil {
		return nil, err
	}

	rows := make([][]string, 0, len(channels))
	for _, channel := range channels {
		mode := ""
		if channel.UsesPublisherConfirms {
			mode = "confirm"
		} else if channel.Transactional {
			mode = "transactional"
		}

		state := "running"
		if channel.IdleSince != "" {
			msSince, err := helpers.MsSince(channel.IdleSince)
			if err != nil {
				state = "idle"
			} else {
				state = fmt.Sprintf("idle (%s)", helpers.FormatUptime(msSince))
			}
		}

		rows = append(rows, []string{
			fmt.Sprintf("%s:%d", channel.ConnectionDetails.PeerHost, channel.ConnectionDetails.PeerPort),
			channel.User,
			mode,
			state,
			strconv.Itoa(channel.UnconfirmedMessageCount),
			strconv.Itoa(channel.PrefetchCount),
			strconv.Itoa(channel.UnacknowledgedMessageCount),
		})
	}

	return rows, nil
}

func (l *Loader) LoadExchanges(ctx context.Context) ([][]string, error) {
	exchanges, err := l.client.ListExchanges()
	if err != nil {
		return nil, err
	}

	rows := make([][]string, 0, len(exchanges))
	for _, exchange := range exchanges {
		name := exchange.Name
		if name == "" {
			name = "(AMQP default)"
		}

		features := []string{}
		if exchange.Durable {
			features = append(features, "D")
		}
		if exchange.Internal {
			features = append(features, "I")
		}

		messageRateIn := ""
		if exchange.MessageStats != nil && exchange.MessageStats.PublishInDetails != nil {
			messageRateIn = strconv.FormatFloat(float64(exchange.MessageStats.PublishInDetails.Rate), 'f', 2, 32) + "/s"
		}
		messageRateOut := ""
		if exchange.MessageStats != nil && exchange.MessageStats.PublishOutDetails != nil {
			messageRateOut = strconv.FormatFloat(float64(exchange.MessageStats.PublishOutDetails.Rate), 'f', 2, 32) + "/s"
		}

		rows = append(rows, []string{
			exchange.Vhost,
			name,
			exchange.Type,
			strings.Join(features, " / "),
			messageRateIn,
			messageRateOut,
		})
	}

	return rows, nil
}

func (l *Loader) LoadQueues(ctx context.Context) ([][]string, error) {
	// TODO: Use PagedListQueuesWithParameters
	queues, err := l.client.ListQueues()
	if err != nil {
		return nil, err
	}

	rows := make([][]string, 0, len(queues))
	for _, queue := range queues {
		features := []string{}
		if queue.Durable {
			features = append(features, "D")
		}

		messageRateIn := ""
		messageRateDeliver := ""
		messageRateAck := ""
		if queue.MessageStats != nil {
			messageRateIn = strconv.FormatFloat(float64(queue.MessageStats.PublishDetails.Rate), 'f', 2, 32) + "/s"
			messageRateDeliver = strconv.FormatFloat(float64(queue.MessageStats.DeliverGetDetails.Rate), 'f', 2, 32) + "/s"
			messageRateAck = strconv.FormatFloat(float64(queue.MessageStats.AckDetails.Rate), 'f', 2, 32) + "/s"
		}

		rows = append(rows, []string{
			queue.Vhost,
			queue.Name,
			queue.Type,
			strings.Join(features, " / "),
			queue.Status,
			strconv.Itoa(queue.MessagesReady),
			strconv.Itoa(queue.MessagesUnacknowledged),
			strconv.Itoa(queue.Messages),
			messageRateIn,
			messageRateDeliver,
			messageRateAck,
		})
	}

	return rows, nil
}

func (l *Loader) LoadUsers(ctx context.Context) ([][]string, error) {
	users, err := l.client.ListUsers()
	if err != nil {
		return nil, err
	}

	rows := make([][]string, 0, len(users))
	for _, user := range users {
		permissions, err := l.client.ListPermissionsOf(user.Name)
		if err != nil {
			return nil, err
		}

		canAccessVhosts := make([]string, 0, len(permissions))
		for _, permission := range permissions {
			canAccessVhosts = append(canAccessVhosts, permission.Vhost)
		}
		canAccessVhostsString := "no access"
		if len(canAccessVhosts) > 0 {
			canAccessVhostsString = strings.Join(canAccessVhosts, ",")
		}

		hasPassword := "✓"
		if !*user.HasPassword {
			hasPassword = "𐄂"
		}

		rows = append(rows, []string{
			user.Name,
			strings.Join(user.Tags, ","),
			canAccessVhostsString,
			hasPassword,
		})
	}

	return rows, nil
}

func (l *Loader) LoadPermissions(ctx context.Context, username string) ([][]string, error) {
	permissions, err := l.client.ListPermissionsOf(username)
	if err != nil {
		return nil, err
	}

	rows := make([][]string, 0, len(permissions))
	for _, permission := range permissions {
		rows = append(rows, []string{
			permission.Vhost,
			permission.Configure,
			permission.Write,
			permission.Read,
		})
	}

	return rows, nil
}

func (l *Loader) LoadVhosts(ctx context.Context) ([][]string, error) {
	vhosts, err := l.client.ListVhosts()
	if err != nil {
		return nil, err
	}

	rows := make([][]string, 0, len(vhosts))
	for _, vhost := range vhosts {
		permissions, err := l.client.ListPermissions()
		if err != nil {
			return nil, err
		}
		userInVhost := make([]string, 0, len(permissions))
		for _, permission := range permissions {
			if permission.Vhost == vhost.Name {
				userInVhost = append(userInVhost, permission.User)
			}
		}

		var clusterState string
		for _, value := range vhost.ClusterState {
			clusterState = value
			break
		}

		rows = append(rows, []string{
			vhost.Name,
			strings.Join(userInVhost, ","),
			clusterState,
			strconv.Itoa(vhost.MessagesReady),
			strconv.Itoa(vhost.MessagesUnacknowledged),
			strconv.Itoa(vhost.Messages),
			strconv.FormatFloat(float64(vhost.RecvOctDetails.Rate), 'f', 2, 32) + " B/s",
			strconv.FormatFloat(float64(vhost.SendOctDetails.Rate), 'f', 2, 32) + " B/s",
			strconv.FormatFloat(float64(vhost.MessagesDetails.Rate), 'f', 2, 32) + "/s",
		})
	}

	return rows, nil
}

func (l *Loader) LoadFeatureFlags(ctx context.Context) ([][]string, error) {
	featureFlags, err := l.client.ListFeatureFlags()
	if err != nil {
		return nil, err
	}

	rows := make([][]string, 0, len(featureFlags))
	for _, featureFlag := range featureFlags {
		if featureFlag.RequireLevel != "none" {
			continue
		}

		state := "✓"
		if featureFlag.State != rabbithole.StateEnabled {
			state = "𐄂"
		}

		rows = append(rows, []string{
			featureFlag.Name,
			"",
			state,
			featureFlag.Desc,
		})
	}

	return rows, nil
}

func (l *Loader) LoadDeprecatedFeatures(ctx context.Context) ([][]string, error) {
	deprecatedFeatures, err := l.client.ListDeprecatedFeatures()
	if err != nil {
		return nil, err
	}

	rows := make([][]string, 0, len(deprecatedFeatures))
	for _, deprecatedFeature := range deprecatedFeatures {
		var phase string
		switch deprecatedFeature.Phase {
		case rabbithole.DeprecationPermittedByDefault:
			phase = "permitted by default"
		case rabbithole.DeprecationDeniedByDefault:
			phase = "denied by default"
		case rabbithole.DeprecationDisconnected:
			phase = "disconnect"
		case rabbithole.DeprecationRemoved:
			phase = "removed"
		default:
			phase = "unknown"
		}

		rows = append(rows, []string{
			deprecatedFeature.Name,
			phase,
			deprecatedFeature.State,
		})
	}

	return rows, nil
}

func (l *Loader) LoadPolicies(ctx context.Context) ([][]string, error) {
	policies, err := l.client.ListPolicies()
	if err != nil {
		return nil, err
	}

	rows := make([][]string, 0, len(policies))
	for _, policy := range policies {
		rows = append(rows, []string{
			policy.Vhost,
			policy.Name,
			policy.Pattern,
			policy.ApplyTo,
			strconv.Itoa(policy.Priority),
		})
	}

	return rows, nil
}

func (l *Loader) ShovelEnabled(ctx context.Context) (bool, error) {
	nodes, err := l.client.ListNodes()
	if err != nil {
		return false, err
	}

	required := map[string]bool{
		"rabbitmq_shovel":            false,
		"rabbitmq_shovel_management": false,
	}

	for _, node := range nodes {
		for _, plugin := range node.ErlangApps {
			if _, exists := required[plugin.Name]; exists {
				required[plugin.Name] = true
			}
		}
	}

	return required["rabbitmq_shovel"] && required["rabbitmq_shovel_management"], nil
}

func (l *Loader) MoveMessages(ctx context.Context, vhost string, sourceQueue string, destinationQueue string) error {
	if sourceQueue == destinationQueue {
		return fmt.Errorf("source and destination queues must be different")
	}

	shovelName := fmt.Sprintf(
		"hutch-move-%s-%s",
		sourceQueue,
		destinationQueue,
	)

	definition := rabbithole.ShovelDefinition{
		SourceURI:           rabbithole.URISet{"amqp:///%2F"},
		SourceProtocol:      "amqp091",
		SourceQueue:         sourceQueue,
		SourcePrefetchCount: 1000,
		SourceDeleteAfter:   rabbithole.DeleteAfter("queue-length"),

		DestinationURI:               rabbithole.URISet{"amqp:///%2F"},
		DestinationProtocol:          "amqp091",
		DestinationQueue:             destinationQueue,
		DestinationAddForwardHeaders: false,

		AckMode: "on-confirm",
	}

	_, err := l.client.DeclareShovel(vhost, shovelName, definition)
	if err != nil {
		return fmt.Errorf("declare shovel: %w", err)
	}

	return nil
}
