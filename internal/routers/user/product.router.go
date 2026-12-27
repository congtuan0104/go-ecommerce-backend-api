package user

import (
	"github.com/congtuan0104/go-ecommerce-backend-api/pkg/response"
	"github.com/gin-gonic/gin"
)

type ProductRouter struct {
}

func (productRouter *ProductRouter) InitProductRouter(Router *gin.RouterGroup) {
	//public router
	productRouterPublic := Router.Group("/products")
	{
		productRouterPublic.GET("/search", response.NotImplemented)
		productRouterPublic.GET("/detail/:id", response.NotImplemented)
	}

	// private router
	productRouterPrivate := Router.Group("/products")
	{
		productRouterPrivate.POST("/favorite", response.NotImplemented)
	}
}
