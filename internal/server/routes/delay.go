package routes

import (
	"fmt"
	"math/rand"
	"net/http"
	"time"

	"crawler/internal/server/dto"

	"github.com/gin-gonic/gin"
)

func GetDelay(c *gin.Context) {
	var params dto.DelayQuery
	if err := c.ShouldBind(&params); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"errors": err,
		})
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
