package routes

import (
	"net/http"

	"crawler/internal/server/dto"

	"github.com/gin-gonic/gin"
)

func GetParse(c *gin.Context) {
	var query dto.CrawlerRequest
	if err := c.ShouldBindQuery(query); err != nil {
		c.JSON(
			http.StatusUnprocessableEntity,
			gin.H{
				"detail": "Validation error",
				"err":    err.Error(),
			},
		)
		return
	}

	data := dto.CrawlerResponse{
		Request: query,
	}
	c.JSON(http.StatusOK, data)
}
