package middleware

import (
	"fmt"

	"crawler/internal/config"
	"crawler/internal/log"

	linuxproc "github.com/c9s/goprocinfo/linux"
	"github.com/gin-gonic/gin"
)

func ServerLimitMiddleware() gin.HandlerFunc {
	enabled := true
	logObject := log.L{Event: log.LogEventLimitMiddlware}
	if _, err := linuxproc.ReadStat("/proc/stat"); err != nil {
		log.S.Warnw(
			"Failed to read CPU stats from /proc/stat. "+
				"CPU load-based request limit middleware will be disabled.",
			logObject,
		)
		enabled = false
	}

	return func(c *gin.Context) {
		select {
		case <-c.Done():
			c.Abort()
		default:
			if !enabled {
				c.Next()
				return
			}

			stat, err := linuxproc.ReadStat("/proc/stat")
			lo := logObject
			lo.Error = err
			if err != nil {
				log.S.Errorw("Failed to read stats from /proc/stat", lo)
				c.Next()
				return
			}

			full := float64(
				stat.CPUStatAll.User + stat.CPUStatAll.Nice +
					stat.CPUStatAll.System + stat.CPUStatAll.Idle +
					stat.CPUStatAll.IOWait + stat.CPUStatAll.IRQ +
					stat.CPUStatAll.SoftIRQ + stat.CPUStatAll.Steal +
					stat.CPUStatAll.Guest + stat.CPUStatAll.GuestNice,
			)
			load := full - float64(stat.CPUStatAll.Idle)
			if load/full*100.0 >= float64(
				config.AppConfig.Server.CpuLoadThreshold,
			) {
				_ = c.Error(fmt.Errorf("server_limit_reached"))
				c.Abort()
				return
			}

			c.Next()
		}
	}
}
