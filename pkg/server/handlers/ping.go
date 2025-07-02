// Package handlers contains common development handlers.
package handlers

import (
	"github.com/gin-gonic/gin"
)

// Ping controller.
//
//	@summary	Ping the service
//	@tags		development
//	@accept		plain
//
//	@produce	json
//
//	@success	200	{string}	string
//
//	@router		/ping [get]
func GetPing(c *gin.Context) {
	c.Set("resp", "pong")
}
