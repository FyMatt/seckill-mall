package repository

import (
	"seckill-mall/internal/domain/model"
)

type AdminRepository interface {
	GetByUsername(username string) (*model.Admin, error)
	GetByID(id int64) (*model.Admin, error)
	Create(admin *model.Admin) error
	Update(admin *model.Admin) error
	List(page, pageSize int) ([]*model.Admin, int64, error)
	Delete(id int64) error
}
