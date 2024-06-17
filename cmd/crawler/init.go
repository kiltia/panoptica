package main

import (
	"fmt"
	"os"

	"crawler/internal/config"
	"crawler/internal/logging"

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

	configFile, status := os.LookupEnv("CONFIG_FILE")
	if !status {
		fmt.Printf("`CONFIG_FILE` env variable not set, using default values")
		config.AppConfig = config.Default()
	} else {
		config.AppConfig = config.Load(configFile)
	}
	logging.Logger = logging.Init()
}
