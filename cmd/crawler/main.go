package main

import (
	"os"

	"crawler/internal/config"
	"crawler/internal/logging"
	"crawler/internal/server"

	"github.com/joho/godotenv"
	log "github.com/sirupsen/logrus"
)

func main() {
	godotenv.Load() // loaded values have lower priority

	configFile, status := os.LookupEnv("CONFIG_FILE")
	if !status {
		log.Warnln("`CONFIG_FILE` env variable not set, using default values")
		config.AppConfig = config.Default()
	} else {
		config.AppConfig = config.Load(configFile)
	}
	logging.Init()
	server.Launch()
	log.Infoln("Server process exited")
}
