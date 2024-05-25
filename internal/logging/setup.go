package logging

import (
	"crawler/internal/config"
	log "github.com/sirupsen/logrus"
)

func Init(c *config.Config) {
	log.SetFormatter(&log.TextFormatter{
		FullTimestamp: true,
		PadLevelText:  true,
	})
	log.SetLevel(c.Log.Level)
}
