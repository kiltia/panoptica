package log

import (
	"crawler/pkg/config"

	"go.uber.org/zap"
)

var S *zap.SugaredLogger

// Configures the global logger.
func Init(
	cfg config.LogConfig,
) {
	conf := zap.NewDevelopmentConfig()
	conf.Level.SetLevel(cfg.Level.Level())

	S = zap.Must(conf.Build()).Sugar()
}
