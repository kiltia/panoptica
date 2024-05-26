package routes

import (
	"net/http"

	"crawler/internal/config"

	"github.com/gin-gonic/gin"
)

func GetVersion(c *gin.Context) {
	c.String(http.StatusOK, config.AppConfig.Version)
}
