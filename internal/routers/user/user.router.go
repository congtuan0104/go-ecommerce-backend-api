package user

import (
	"github.com/congtuan0104/go-ecommerce-backend-api/pkg/response"

	"github.com/congtuan0104/go-ecommerce-backend-api/internal/wire"
	"github.com/gin-gonic/gin"
)

type UserRouter struct {
}

func (userRouter *UserRouter) InitUserRouter(Router *gin.RouterGroup) {
	userController := wire.InitUserRouterHandler()

	userRouterPublic := Router.Group("/")
	{
		userRouterPublic.POST("/register", userController.Register)
		userRouterPublic.POST("/login", response.NotImplemented)
		userRouterPublic.POST("/otp", response.NotImplemented)
	}

	//private route
	userRouterPrivate := Router.Group("/user")
	// userRouterPrivate.Use(RateLimit())
	// userRouterPrivate.Use(Authentication())
	// userRouterPrivate.Use(Authorization())
	{
		userRouterPrivate.GET("/user-info", response.NotImplemented)
	}
}
