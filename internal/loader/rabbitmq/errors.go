package rabbitmq

import "strings"

func IsAuthenticationError(err error) bool {
	return err != nil && strings.Contains(err.Error(), "401 Unauthorized")
}
