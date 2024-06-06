package main

import (
	"fmt"
	"os"

	"crawler/internal/config"
	"crawler/internal/logging"
	"crawler/internal/server"

	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

func main() {
	// loaded values have lower priority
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
	if err := logging.Init(); err != nil {
		zap.S().Panicw("Logger initialization failed", "err", err)
	}
	defer zap.S().Sync() //nolint: errcheck

	server.Launch()
	zap.S().Info("Server process exited")
}
