package config

import (
	"fmt"
	"os"
	"path/filepath"

	"go.yaml.in/yaml/v2"
)

type Config struct {
	Default  string    `yaml:"default"`
	Clusters []Cluster `yaml:"clusters"`
}

type Cluster struct {
	Name        string `yaml:"name"`
	URL         string `yaml:"url"`
	Username    string `yaml:"username"`
	UsernameEnv string `yaml:"username_env,omitempty"`
	Password    string `yaml:"password,omitempty"`
	PasswordEnv string `yaml:"password_env,omitempty"`
}

func ResolveEnv(env string, dest *string) error {
	if env == "" {
		return nil
	}

	value, ok := os.LookupEnv(env)
	if !ok {
		return fmt.Errorf("environment variable %q is not set", env)
	}

	*dest = value
	return nil
}

func CreateDefault() error {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return err
	}

	dir := filepath.Join(configDir, "hutch")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}

	path := filepath.Join(dir, "config.yaml")
	if _, err := os.Stat(path); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}

	defaultConfig := Config{
		Default: "local",
		Clusters: []Cluster{
			{
				Name:        "local",
				URL:         "http://localhost:15672",
				Username:    "guest",
				PasswordEnv: "HUTCH_LOCAL_PASSWORD",
			},
		},
	}

	data, err := yaml.Marshal(defaultConfig)
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0600)
}

func Load() (*Config, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}

	path := filepath.Join(configDir, "hutch", "config.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	return &cfg, nil
}

func (c *Config) GetCluster(name string) (*Cluster, error) {
	if name == "" {
		name = c.Default
	}

	for i := range c.Clusters {
		if c.Clusters[i].Name == name {
			cluster := c.Clusters[i]
			if err := ResolveEnv(cluster.UsernameEnv, &cluster.Username); err != nil {
				return nil, err
			}
			if err := ResolveEnv(cluster.PasswordEnv, &cluster.Password); err != nil {
				return nil, err
			}
			return &cluster, nil
		}
	}

	return nil, fmt.Errorf("cluster %q not found", name)
}
