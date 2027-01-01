package handler

import (
	"errors"
	"io"
	"net/http"

	"github.com/congtuan0104/go-ecommerce-backend-api/internal/modules/user/dto"
	"github.com/congtuan0104/go-ecommerce-backend-api/internal/modules/user/service"
	"github.com/congtuan0104/go-ecommerce-backend-api/pkg/response"
	"github.com/congtuan0104/go-ecommerce-backend-api/pkg/validation"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type UserHandler struct {
	userService *service.Service
}

func NewUserHandler(userService *service.Service) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

func (uc *UserHandler) Register(ctx *gin.Context) {
	var req dto.RegisterRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		var validationErrors validator.ValidationErrors

		if errors.Is(err, io.EOF) {
			response.Error(
				ctx,
				http.StatusBadRequest,
				response.CodeBadRequest,
				"Request body is required",
			)
			return
		}

		if errors.As(err, &validationErrors) {
			fieldErrors := validation.FormatErrors(validationErrors)

			response.Error(
				ctx,
				http.StatusUnprocessableEntity,
				response.CodeValidation,
				"",
				fieldErrors...,
			)
			return
		}

		response.Error(
			ctx,
			http.StatusBadRequest,
			response.CodeBadRequest,
			"Invalid request body",
		)
		return
	}

	response.Error(
		ctx,
		http.StatusNotImplemented,
		response.CodeNotImplemented,
		"registration not implemented",
	)
}
