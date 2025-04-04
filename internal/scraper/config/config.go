package config

import (
	"fmt"
	"os"
	"strings"

	"crawler/internal/scraper/util"

)

var C Config

func Load() {
	if err := envconfig.Process(context.Background(), &C); err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}
}

func LoadEnvs(cfg Config) Config {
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
			"INFO: API_KEYS env variable is not set, not " +
				"appending anything to the set of keys defined in the " +
				"config file.",
		)
	}

	if mongodbUser, ok := os.LookupEnv("MONGODB_USER"); ok {
		cfg.Mongo.Username = mongodbUser
	} else {
		fmt.Println("INFO: MONGODB_USER env variable is not set, using value from the config file")
	}

	if mongodbPassword, ok := os.LookupEnv("MONGODB_PASSWORD"); ok {
		cfg.Mongo.Password = mongodbPassword
	} else {
		fmt.Println("INFO: MONGODB_PASSWORD env variable is not set, using value from the config file")
	}

	if user, ok := os.LookupEnv("METADATA_CONNECTION_USERNAME"); ok {
		cfg.Metadata.Connection.Username = user
	} else {
		fmt.Println("INFO: METADATA_CONNECTION_USERNAME env variable is not set, using value from the config file")
	}

	if pass, ok := os.LookupEnv("METADATA_CONNECTION_PASSWORD"); ok {
		cfg.Metadata.Connection.Password = pass
	} else {
		fmt.Println("INFO: METADATA_CONNECTION_PASSWORD env variable is not set, using value from the config file")
	}

	if release, ok := os.LookupEnv("RELEASE"); ok {
		cfg.Version = release
	} else {
		fmt.Println("INFO: RELEASE env variable is not set, using value from the config file")
	}
	return cfg
}
