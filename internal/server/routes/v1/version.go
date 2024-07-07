package v1routes

import (
	"net/http"

	"crawler/internal/config"

	"github.com/gin-gonic/gin"
)

// Crawler version controller.
//
//	@summary	Get Crawler version
//	@tags		misc
//	@accept		json
//
//	@produce	plain
//
//	@success	200	{string}	string
//
//	@router		/version [get]
func GetVersion(c *gin.Context) {
	c.String(http.StatusOK, config.AppConfig.Version)
}
