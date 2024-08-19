package config

import (
	"fmt"
	"os"
	"strings"

	"crawler/internal/util"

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

func LoadEnvs(cfg appConfig) appConfig {
	apiKeys, ok := os.LookupEnv("API_KEYS")
	if ok {
		apiKeysList := strings.Split(apiKeys, "\n")
		cfg.ApiKeys = append(
			cfg.ApiKeys,
			util.Filter(
				apiKeysList,
				func(key string) bool {
					return len(key) > 0
				},
			)...,
		)
	} else {
		fmt.Println(
			"WARNING: API_KEYS env variable is not set, not " +
				"appending anything to the set of keys defined in the " +
				"config file.",
		)
	}

	if mongodbUser, ok := os.LookupEnv("MONGODB_USER"); ok {
		cfg.Mongo.Username = mongodbUser
	} else {
		fmt.Println("WARNING: MONGODB_USER env variable is not set, using value from the config file")
	}

	if mongodbPassword, ok := os.LookupEnv("MONGODB_PASSWORD"); ok {
		cfg.Mongo.Username = mongodbPassword
	} else {
		fmt.Println("WARNING: MONGODB_PASSWORD env variable is not set, using value from the config file")
	}

	if user, ok := os.LookupEnv("METADATA_CONNECTION_USERNAME"); ok {
		cfg.Metadata.Connection.Username = user
	} else {
		fmt.Println("WARNING: METADATA_CONNECTION_USERNAME env variable is not set, using value from the config file")
	}

	if pass, ok := os.LookupEnv("METADATA_CONNECTION_PASSWORD"); ok {
		cfg.Metadata.Connection.Password = pass
	} else {
		fmt.Println("WARNING: METADATA_CONNECTION_PASSWORD env variable is not set, using value from the config file")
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
