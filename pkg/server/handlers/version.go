package handlers

import (
	"crawler/internal/scraper/config"

	"github.com/gin-gonic/gin"
)

// Version controller.
//
//	@summary	Get version
//	@tags		development
//	@accept		plain
//
//	@produce	json
//
//	@success	200	{string}	string
//
//	@router		/version [get]
func GetVersion(c *gin.Context) {
	c.Set("resp", config.C.Release)
}
