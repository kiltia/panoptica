package routes

import (
	"net/http"

	"crawler/internal/fetcher"
	"crawler/internal/server/dto"
	"crawler/internal/state"

	"github.com/gin-gonic/gin"
)

func GetFetch(c *gin.Context) {
	var query dto.FetchQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		_ = c.Error(err)
		return
	}

    var data fetcher.FetchData
    var err error
	if query.Headless {
		data, err = state.AppState.Fetcher.HeadlessFetch(query.Url)
	} else {
		data, err = state.AppState.Fetcher.SimpleFetch(query.Url)
	}

    if err != nil {
        _ = c.Error(err)
        return
    }
    c.JSON(http.StatusOK, data)
}
