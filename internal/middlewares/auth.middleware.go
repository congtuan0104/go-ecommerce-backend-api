package middlewares

import (
	"fmt"
	"net/http"

	"github.com/congtuan0104/go-ecommerce-backend-api/pkg/response"
	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		headers := c.Request.Header

		authorization := headers.Get("Authorization")
		fmt.Println("Authorization", authorization)

		if authorization == "" {
			response.Error(c, http.StatusUnauthorized, response.CodeUnauthorized, "")
			c.Abort()
			return
		}
		c.Next()
	}
}
