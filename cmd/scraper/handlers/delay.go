package handlers

import (
	"fmt"
	"math/rand"
	"net/http"
	"time"

	"crawler/internal/scraper/server/dto"

	"github.com/gin-gonic/gin"
)

// Delayed response controller.
//
//	@summary	Get delayed response
//	@tags		misc
//	@accept		plain
//
//	@produce	json
//
//	@param		request	query		dto.DelayQuery	false "Query params"
//
//	@success	200		{object}	any
//
//	@failure	400		{object}	any
//
//	@router		/delay [get]
//
//	@security ApiKeyAuth
func GetDelay(c *gin.Context) {
	var params dto.DelayQuery
	if err := c.ShouldBindQuery(&params); err != nil {
		c.Set("resp", gin.H{})
		_ = c.Error(err).SetType(gin.ErrorTypeBind)
		return
	}

	if params.Seconds < 0 {
		c.Set("status", http.StatusBadRequest)
		c.Set("resp", gin.H{
			"detail": "Seconds must be a non-negative integer",
		})
		return
	}

	var dur time.Duration
	if params.RandomDelay {
		dur = time.Duration(rand.Intn(params.Seconds)) * time.Second
	} else {
		dur = time.Duration(params.Seconds) * time.Second
	}

	time.Sleep(dur)
	c.Set("resp", gin.H{
		"message": fmt.Sprintf("Response after %.2f seconds", dur.Seconds()),
	})
}
