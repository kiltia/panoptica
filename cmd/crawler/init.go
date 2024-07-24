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
			"godotenv failed to load .env file, err: %v\n"+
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
	if err := config.Validate(cfg); err != nil {
		panic(fmt.Errorf("config error, reason: %s", err))
	}
	config.AppConfig = cfg

	log.Init()
}
