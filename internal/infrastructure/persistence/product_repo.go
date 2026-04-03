package persistence

import (
	"seckill-mall/internal/domain/model"
	"seckill-mall/internal/domain/repository"

	"gorm.io/gorm"
)

type productRepository struct {
	db *gorm.DB
}

func NewProductRepository() repository.ProductRepository {
	return &productRepository{db: DB}
}

func (r *productRepository) GetByID(id int64) (*model.Product, error) {
	var product model.Product
	err := r.db.Where("id = ? AND is_deleted = 0", id).First(&product).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *productRepository) Create(product *model.Product) error {
	return r.db.Create(product).Error
}

func (r *productRepository) Update(product *model.Product) error {
	return r.db.Model(product).Updates(product).Error
}

func (r *productRepository) List(page, pageSize int, status int8) ([]*model.Product, int64, error) {
	var list []*model.Product
	var total int64

	db := r.db.Model(&model.Product{}).Where("is_deleted = 0")
	if status != -1 {
		db = db.Where("status = ?", status)
	}

	err := db.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = db.Offset((page - 1) * pageSize).Limit(pageSize).Order("create_time DESC").Find(&list).Error
	return list, total, err
}

func (r *productRepository) UpdateStatus(id int64, status int8) error {
	return r.db.Model(&model.Product{}).Where("id = ?", id).Update("status", status).Error
}
