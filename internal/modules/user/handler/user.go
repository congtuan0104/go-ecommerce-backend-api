package handler

import (
	"github.com/congtuan0104/go-ecommerce-backend-api/internal/modules/user/service"
	"github.com/gin-gonic/gin"
	"net/http"
)

type UserHandler struct {
	userService service.IUserService
}

func NewUserHandler(userService service.IUserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

func (uc *UserHandler) Register(ctx *gin.Context) {
	ctx.JSON(http.StatusNotImplemented, gin.H{"error": "registration not implemented"})
}
