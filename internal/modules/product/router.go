package product

import (
	"github.com/congtuan0104/go-ecommerce-backend-api/pkg/response"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(api *gin.RouterGroup) {
	products := api.Group("/products")
	products.GET("/search", response.NotImplemented)
	products.GET("/detail/:id", response.NotImplemented)
	products.POST("/favorite", response.NotImplemented)
}
