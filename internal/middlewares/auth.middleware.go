package middlewares

import (
	"fmt"

	"github.com/congtuan0104/go-ecommerce-backend-api/pkg/response"
	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		headers := c.Request.Header

		authorization := headers.Get("Authorization")
		fmt.Println("Authorization", authorization)

		if authorization == "" {
			// c.JSON(http.StatusUnauthorized, gin.H{"message": "Unauthorized"})
			response.ErrorResponse(c, response.ErrorInvalidToken, "")
			c.Abort()
			return
		}
		c.Next()
	}
}
