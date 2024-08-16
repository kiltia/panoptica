package v1routes

import (
	"crawler/internal/config"

	"github.com/gin-gonic/gin"
)

// Crawler version controller.
//
//	@summary	Get Crawler version
//	@tags		misc
//	@accept		plain
//
//	@produce	json
//
//	@success	200	{string}	string
//
//	@router		/version [get]
func GetVersion(c *gin.Context) {
	c.Set("resp", config.AppConfig.Version)
}
