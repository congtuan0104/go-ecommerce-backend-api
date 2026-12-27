package repository

import (
	"context"

	"github.com/congtuan0104/go-ecommerce-backend-api/internal/modules/user/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }

func New(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) FindByUUID(ctx context.Context, id uuid.UUID) (model.User, error) {
	var u model.User
	err := r.db.WithContext(ctx).Where("uuid = ?", id).First(&u).Error
	return u, err
}
