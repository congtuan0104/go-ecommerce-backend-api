package manager

import (
	"github.com/congtuan0104/go-ecommerce-backend-api/pkg/response"
	"github.com/gin-gonic/gin"
)

type UserRouter struct {
}

func (userRouter *UserRouter) InitUserRoute(Router *gin.RouterGroup) {
	userRouterPrivate := Router.Group("/admin")
	// adminRouterPrivate.Use(Authentication())
	// adminRouterPrivate.Use(CheckAdmin())
	{
		userRouterPrivate.GET("/list-user", response.NotImplemented)
		userRouterPrivate.GET("/search-user", response.NotImplemented)
	}
}
