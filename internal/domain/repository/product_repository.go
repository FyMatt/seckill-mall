package repository

import (
	"seckill-mall/internal/domain/model"
)

type ProductRepository interface {
	GetByID(id int64) (*model.Product, error)
	Create(product *model.Product) error
	Update(product *model.Product) error
	List(page, pageSize int, status int8) ([]*model.Product, int64, error)
	UpdateStatus(id int64, status int8) error
}
