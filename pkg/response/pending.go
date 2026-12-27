package response

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

func NotImplemented(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"error": "not implemented"})
}
