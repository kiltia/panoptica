package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

var AppConfig appConfig

// Loads config from a file.
func Load(configFile string) appConfig {
	content, err := os.ReadFile(configFile)
	if err != nil {
		fmt.Printf(
			"Failed to load application config file %q. Error: %s\n",
			configFile,
			err,
		)
		panic("failed to load the config")
	}
	var cfg appConfig
	err = yaml.Unmarshal(content, &cfg)
	if err != nil {
		fmt.Printf(
			"Failed to unmarshal config file %s. Error %s\n",
			configFile,
			err,
		)
		panic("failed to load the config")
	}
	return cfg
}

func Validate(cfg appConfig) error {
	if cfg.Server.MaxConnections < cfg.Server.MaxRequests {
		return fmt.Errorf(
			"max_connections must be greater than or equal to max_requests",
		)
	}
	if cfg.Server.MaxRequests < cfg.Server.MaxConcurrentRequests {
		return fmt.Errorf(
			"max_requests must be greater than or equal to max_concurrent_requests",
		)
	}
	return nil
}
