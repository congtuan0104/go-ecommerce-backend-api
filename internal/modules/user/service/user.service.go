package service

import (
	"github.com/congtuan0104/go-ecommerce-backend-api/internal/modules/user/repository"
	"github.com/congtuan0104/go-ecommerce-backend-api/pkg/response"
)

type IUserService interface {
	Register(email string, password string) int
}

type userService struct {
	userRepo repository.IUserRepository
}

func NewUserService(userRepo repository.IUserRepository) IUserService {
	return &userService{
		userRepo: userRepo,
	}
}

// Register implements [IUserService].
func (us *userService) Register(email string, password string) int {
	// 1. check email exists
	if us.userRepo.GetUserByEmail(email) {
		return response.ErrorCodeUserHasExists
	}

	return response.ErrCodeSuccess
}
