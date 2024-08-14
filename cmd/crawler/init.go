package main

import (
	"fmt"
	"os"

	"crawler/internal/config"
	"crawler/internal/log"

	"github.com/joho/godotenv"
)

func init() {
	if err := godotenv.Load(); err != nil {
		fmt.Printf(
			"WARNING: godotenv failed to load .env file: %v\n"+
				"continuing...\n",
			err,
		)
	}

	configFile, ok := os.LookupEnv("CONFIG_FILE")
	if !ok {
		panic(
			"CONFIG_FILE env variable is not set, please provide the config file",
		)
	}
	cfg := config.Load(configFile)
	cfg = config.LoadEnvs(cfg)
	if err := config.Validate(cfg); err != nil {
		panic(fmt.Sprintf("config validation error: %v", err))
	}

	config.AppConfig = cfg

	log.Init()
}
