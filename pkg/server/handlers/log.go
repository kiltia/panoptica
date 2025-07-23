package handlers

import (
	"context"
	"time"

	"crawler/pkg/config"
	"crawler/pkg/errors"
	"crawler/pkg/models"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func LogHandler(
	cfg *config.Config,
	globalCtx context.Context,
) func(c *gin.Context, in *models.LogInput) error {
	return func(c *gin.Context, in *models.LogInput) error {
		previousLevel := cfg.Log.Level.Level()

		logger := zap.S().With(
			"level", in.Level,
			"duration", in.Duration,
		)
		logger.Debug("Temporarily changing log level")

		for {
			old := cfg.Log.Active.Load()
			if old {
				return errors.New(
					"log_level_already_switched",
					"Logging is already changed via API, try again later",
					nil,
				)
			}
			ok := cfg.Log.Active.CompareAndSwap(old, true)
			if ok {
				break
			}
		}

		cfg.Log.Level.SetLevel(in.Level.Level)
		cfg.Log.Active.Store(true)
		logger.Info("Temporarily changed log level")
		go func() {
			select {
			case <-globalCtx.Done():
				return
			case <-time.After(in.Duration.Duration):
				cfg.Log.Level.SetLevel(previousLevel)
				cfg.Log.Active.Store(false)
			}
		}()

		return nil
	}
}
