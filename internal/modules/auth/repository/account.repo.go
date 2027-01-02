package repository

import (
	"context"

	"github.com/congtuan0104/go-ecommerce-backend-api/internal/modules/auth/model"
	"gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }

func New(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Create(
	ctx context.Context,
	account *model.Account,
) error {
	return r.db.
		WithContext(ctx).
		Create(account).
		Error
}

func (r *Repository) FindByEmail(
	ctx context.Context,
	email string,
) (*model.Account, error) {
	var account model.Account

	err := r.db.
		WithContext(ctx).
		Where("email = ?", email).
		Take(&account).
		Error

	if err != nil {
		return nil, err
	}

	return &account, nil
}

func (r *Repository) FindByID(
	ctx context.Context,
	id int64,
) (*model.Account, error) {
	var account model.Account

	err := r.db.WithContext(ctx).First(&account, id).Error

	if err != nil {
		return nil, err
	}

	return &account, nil
}
