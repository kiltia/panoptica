package middleware

import (
	"fmt"

	"crawler/internal/config"

	"github.com/gin-gonic/gin"
)

func ServerLimitMiddleware() gin.HandlerFunc {
	// static state
	currReq := make(
		chan bool,
		config.AppConfig.Server.MaxConcurrentRequests,
	)
	reqQueue := make(
		chan bool,
		config.AppConfig.Server.MaxRequests,
	)

	// MaxConnections > MaxRequests > MaxConcurrentRequests
	return func(ctx *gin.Context) {
		select {
		case <-ctx.Done():
			ctx.Abort()
		case reqQueue <- true:
			select {
			case <-ctx.Done():
				ctx.Abort()
			case currReq <- true:
				ctx.Next()
				<-currReq
			}
			<-reqQueue
		default:
			_ = ctx.Error(fmt.Errorf("server_limit_reached"))
			ctx.Abort()
		}
	}
}
