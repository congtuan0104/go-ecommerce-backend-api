package user

import (
	"github.com/congtuan0104/go-ecommerce-backend-api/internal/modules/user/handler"
	"github.com/congtuan0104/go-ecommerce-backend-api/pkg/response"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(api *gin.RouterGroup, h *handler.UserHandler) {
	api.POST("/register", h.Register)
	api.POST("/login", response.NotImplemented)
	api.POST("/otp", response.NotImplemented)
	api.GET("/user/user-info", response.NotImplemented)
	admin := api.Group("/admin")
	admin.POST("/login", response.NotImplemented)
	admin.GET("/active-user", response.NotImplemented)
	admin.GET("/list-user", response.NotImplemented)
	admin.GET("/search-user", response.NotImplemented)
}
