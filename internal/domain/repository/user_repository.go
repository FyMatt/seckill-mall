package repository

import (
	"seckill-mall/internal/domain/model"
)

type UserRepository interface {
	GetByPhone(phone string) (*model.User, error)
	GetByID(id int64) (*model.User, error)
	Create(user *model.User) error
	Update(user *model.User) error
}
