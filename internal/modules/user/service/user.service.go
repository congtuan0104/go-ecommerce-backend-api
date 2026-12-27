package service

import (
	"context"

	"github.com/congtuan0104/go-ecommerce-backend-api/internal/modules/user/model"
	"github.com/google/uuid"
)

type Repository interface {
	FindByUUID(context.Context, uuid.UUID) (model.User, error)
}

type Service struct{ users Repository }

func New(users Repository) *Service { return &Service{users: users} }
func (s *Service) GetUser(ctx context.Context, id uuid.UUID) (model.User, error) {
	return s.users.FindByUUID(ctx, id)
}
