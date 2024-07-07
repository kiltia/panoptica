package v1routes

import (
	"fmt"
	"math/rand"
	"net/http"
	"time"

	"crawler/internal/server/dto"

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
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"errors": err,
		})
		return
	}

	if params.Seconds < 0 {
		c.JSON(http.StatusBadRequest, gin.H{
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
	c.JSON(http.StatusOK, gin.H{
		"message": fmt.Sprintf("Response after %.2f seconds", dur.Seconds()),
	})
}
