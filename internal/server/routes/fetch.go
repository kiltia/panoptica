package routes

import (
	"net/http"

	"crawler/internal/server/dto"
	"crawler/internal/state"

	"github.com/gin-gonic/gin"
)

func GetFetch(c *gin.Context) {
	var query dto.FetchQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.Error(err)
		return
	}

	text, _, err := state.AppState.Fetcher.Fetch(query.Url)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"text": text})
}
