package config

import "os"

type Config struct {
	RabbitMQURL      string
	RabbitMQUsername string
	RabbitMQPassword string
}

func Load() Config {
	return Config{
		RabbitMQURL:      getEnv("HUTCH_RABBITMQ_URL", "http://localhost:15672"),
		RabbitMQUsername: getEnv("HUTCH_RABBITMQ_USERNAME", "guest"),
		RabbitMQPassword: getEnv("HUTCH_RABBITMQ_PASSWORD", "guest"),
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
