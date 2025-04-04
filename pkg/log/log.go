package log

import (
	"crawler/pkg/config"

	"go.uber.org/zap"
)

var S *zap.SugaredLogger

// Configures the global logger.
func Init(
	C *config.LogConfig,
) {
	var level zap.AtomicLevel

	conf := zap.NewDevelopmentConfig()
	conf.Level = level

	S = zap.Must(conf.Build()).Sugar()
}
