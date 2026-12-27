package manager

import (
	"github.com/congtuan0104/go-ecommerce-backend-api/pkg/response"
	"github.com/gin-gonic/gin"
)

type AdminRouter struct {
}

func (adminRouter *AdminRouter) InitAdminRoute(Router *gin.RouterGroup) {
	adminRouterPublic := Router.Group("/admin")
	adminRouterPublic.POST("/login", response.NotImplemented)

	adminRouterPrivate := Router.Group("/admin")
	// adminRouterPrivate.Use(Authentication())
	// adminRouterPrivate.Use(CheckAdmin())
	{
		adminRouterPrivate.GET("/active-user", response.NotImplemented)
	}
}
