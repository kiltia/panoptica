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
	godotenv.Load() // loaded values have lower priority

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
	defer zap.S().Sync()

	server.Launch()
	zap.S().Info("Server process exited")
}
