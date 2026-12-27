package model

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	UUID     uuid.UUID `gorm:"column:uuid; type:varchar(255); not null; unique"`
	UserName string    `gorm:"column:user_name; type:varchar(255);"`
	IsActive bool      `gorm:"column:is_active; type:boolean; default:true"`
	Roles    []Role    `gorm:"many2many:go_user_roles;"`
}

func (u *User) TableName() string {
	return "go_user"
}
