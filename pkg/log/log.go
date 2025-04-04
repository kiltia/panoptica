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

	conf := zap.NewDevelopmentConfig()
	conf.Level = C.Level

	S = zap.Must(conf.Build()).Sugar()
}
