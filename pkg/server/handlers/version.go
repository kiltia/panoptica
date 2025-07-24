package handlers

import (
	"os"

	"github.com/gin-gonic/gin"
)

func GetVersion(c *gin.Context) (string, error) {
	return os.Getenv("RELEASE"), nil
}
