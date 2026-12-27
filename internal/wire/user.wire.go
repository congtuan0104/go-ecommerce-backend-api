//go:build wireinject

//go:generate go run github.com/google/wire/cmd/wire

package wire

import (
	"github.com/congtuan0104/go-ecommerce-backend-api/internal/modules/user/handler"
	"github.com/congtuan0104/go-ecommerce-backend-api/internal/modules/user/repository"
	"github.com/congtuan0104/go-ecommerce-backend-api/internal/modules/user/service"
	"github.com/google/wire"
)

func InitUserRouterHandler() *handler.UserHandler {
	wire.Build(
		repository.NewUserRepo,
		service.NewUserService,
		handler.NewUserHandler,
	)

	return new(handler.UserHandler)
}
