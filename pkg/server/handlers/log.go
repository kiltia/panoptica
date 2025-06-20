package handlers

import (
	"context"
	"net/http"
	"time"

	"crawler/pkg/config"
	"crawler/pkg/dto"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Log controller.
//
//	@summary	Temporarily changes log level
//	@tags		development
//	@accept		plain
//
//	@produce	json
//
//	@param		request	query	dto.LogRequest	false	"Request body"
//
//	@router		/log [get]
func LogHandler(
	cfg *config.Config,
	c *gin.Context,
	globalCtx context.Context,
) {
	var request dto.LogRequest

	if err := c.ShouldBindQuery(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}
	previousLevel := cfg.Log.Level.Level()
	parsed, err := zapcore.ParseLevel(request.Level)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	t, err := time.ParseDuration(request.Duration)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	zap.S().Debugw(
		"Temporarily changing log level",
		"level", parsed,
		"duration", t,
	)

	for {
		old := cfg.Log.Active.Load()
		if old {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Logging is already changed via via API, try later",
			})
			return
		}
		ok := cfg.Log.Active.CompareAndSwap(old, true)
		if ok {
			break
		}
	}

	cfg.Log.Level.SetLevel(parsed)
	cfg.Log.Active.Store(true)
	zap.L().
		Info("Temporarily changed log level", zap.String("level", parsed.String()))
	go func() {
		select {
		case <-globalCtx.Done():
			return
		case <-time.After(t):
			cfg.Log.Level.SetLevel(previousLevel)
			cfg.Log.Active.Store(false)
		}
	}()
	c.JSON(http.StatusOK, gin.H{})
}
