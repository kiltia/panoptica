package handlers

import (
	"context"
	"net/http"
	"time"

	"crawler/pkg/config"
	"crawler/pkg/models"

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
//	@param		request	query	models.LogRequest	false	"Request body"
//
//	@router		/log [get]
func LogHandler(
	cfg *config.Config,
	c *gin.Context,
	globalCtx context.Context,
) {
	var request models.LogRequest

	if err := c.ShouldBindQuery(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}
	previousLevel := cfg.Log.Level.Level()
	parsedLevel, err := zapcore.ParseLevel(request.Level)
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

	logger := zap.S().With(
		"level", parsedLevel,
		"duration", t,
	)

	logger.Debugw(
		"Temporarily changing log level",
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

	cfg.Log.Level.SetLevel(parsedLevel)
	cfg.Log.Active.Store(true)
	logger.Infow("Temporarily changed log level")
	go func() {
		select {
		case <-globalCtx.Done():
			return
		case <-time.After(t):
			cfg.Log.Level.SetLevel(previousLevel)
			cfg.Log.Active.Store(false)
		}
	}()
	c.JSON(http.StatusOK, nil)
}
