package repository

import (
	"seckill-mall/internal/domain/model"
)

type UserAddressRepository interface {
	GetList(userID int64) ([]*model.UserAddress, error)
	GetByID(id int64, userID int64) (*model.UserAddress, error)
	Create(address *model.UserAddress) error
	Update(address *model.UserAddress) error
	Delete(id int64, userID int64) error
	CancelDefault(userID int64) error
}
