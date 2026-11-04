package helpers

import (
	"fmt"
	"strings"
	"time"
)

func FormatUptime(ms uint64) string {
	d := time.Duration(ms) * time.Millisecond

	years := int(d.Hours() / 24 / 365)
	days := int(d.Hours()/24) % 365
	hours := int(d.Hours()) % 24
	minutes := int(d.Minutes()) % 60

	var parts []string
	if years > 0 {
		parts = append(parts, fmt.Sprintf("%dy", years))
	}
	if days > 0 {
		parts = append(parts, fmt.Sprintf("%dd", days))
	}
	if hours > 0 {
		parts = append(parts, fmt.Sprintf("%dh", hours))
	}
	if minutes > 0 {
		parts = append(parts, fmt.Sprintf("%dm", minutes))
	}

	if len(parts) == 0 {
		return "0m"
	}

	return strings.Join(parts, " ")
}

func MsSince(t string) (uint64, error) {
	parsed, err := time.Parse(time.RFC3339Nano, t)
	if err != nil {
		return 0, err
	}
	return uint64(time.Since(parsed).Milliseconds()), nil
}
