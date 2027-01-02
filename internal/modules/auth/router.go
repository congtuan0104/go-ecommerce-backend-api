package auth

import (
	"github.com/congtuan0104/go-ecommerce-backend-api/internal/modules/auth/handler"
	"github.com/congtuan0104/go-ecommerce-backend-api/pkg/response"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(api *gin.RouterGroup, h *handler.AuthHandler) {
	api.POST("/register", h.Register)
	api.POST("/login", response.NotImplemented)
}
