package repository

import (
	"seckill-mall/internal/domain/model"
)

type PermissionRepository interface {
	GetByID(id int64) (*model.Permission, error)
	Create(permission *model.Permission) error
	Update(permission *model.Permission) error
	List() ([]*model.Permission, error)
	Delete(id int64) error
	GetTree() ([]*model.Permission, error)
}
