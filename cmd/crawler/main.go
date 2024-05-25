package main

import (
	"crawler/internal/config"
	"crawler/internal/logging"
	"crawler/internal/server"

	log "github.com/sirupsen/logrus"
)

func main() {
	config := config.Load()
	logging.Init(config)
	server.Launch(config)
	log.Infoln("Server process exited")
}
