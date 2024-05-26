package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetParse(c *gin.Context) {
	c.String(http.StatusOK, "TODO")
}
