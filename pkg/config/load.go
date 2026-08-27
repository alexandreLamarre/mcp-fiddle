package config

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/viper"
)

const envPrefix = "MCP"

var serverKeys = []string{"listen_address", "public_url", "issuer", "audience"}

func LoadServer(path string) (*ServerConfig, error) {
	v := viper.New()
	v.SetConfigFile(path)
	v.SetConfigType("yaml")
	v.SetEnvPrefix(envPrefix)
	for _, key := range serverKeys {
		if err := v.BindEnv(key); err != nil {
			return nil, fmt.Errorf("failed to bind env var for %s : %w", key, err)
		}
	}

	if err := v.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if !errors.As(err, &notFound) && !os.IsNotExist(err) {
			return nil, fmt.Errorf("failed to read config file %s : %w", path, err)
		}
	}

	cfg := &ServerConfig{}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config : %w", err)
	}

	// for compat with cloud run
	if port := os.Getenv("PORT"); port != "" {
		cfg.ListenAddress = ":" + port
	}

	if err := cfg.normalize(); err != nil {
		return nil, err
	}
	return cfg, nil
}
