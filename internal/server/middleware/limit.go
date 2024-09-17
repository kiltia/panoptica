package middleware

import (
	"fmt"

	"crawler/internal/config"
	"crawler/internal/log"
	"crawler/internal/state"

	"github.com/gin-gonic/gin"
)

// Middleware limits the number of requests to the server based
// on the CPU load percentage.
func ServerLimitMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.URL.Path == "/ping" || state.AppState.LoadMonitor == nil {
			c.Next()
			return
		}

		load := state.AppState.LoadMonitor.CpuLoadPercent()
		logObject := log.L{
			Event: log.LogEventLimitMiddlware,
			Extra: []any{"load", fmt.Sprintf("%.2f%%", load)},
		}
		log.S.Debugw("CPU load", logObject)
		if config.AppConfig.Server.CpuLoadThreshold > 0 &&
			load > float64(
				config.AppConfig.Server.CpuLoadThreshold,
			) {
			_ = c.Error(fmt.Errorf("server_limit_reached"))
			c.Abort()
			return
		}

		c.Next()
	}
}
