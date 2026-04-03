package persistence

import (
	"seckill-mall/internal/domain/model"
	"seckill-mall/internal/domain/repository"

	"gorm.io/gorm"
)

type adminRepository struct {
	db *gorm.DB
}

func NewAdminRepository() repository.AdminRepository {
	return &adminRepository{db: DB}
}

func (r *adminRepository) GetByUsername(username string) (*model.Admin, error) {
	var admin model.Admin
	err := r.db.Where("username = ? AND is_deleted = 0", username).First(&admin).Error
	if err != nil {
		return nil, err
	}
	return &admin, nil
}

func (r *adminRepository) GetByID(id int64) (*model.Admin, error) {
	var admin model.Admin
	err := r.db.Where("id = ? AND is_deleted = 0", id).First(&admin).Error
	if err != nil {
		return nil, err
	}
	return &admin, nil
}

func (r *adminRepository) Create(admin *model.Admin) error {
	return r.db.Create(admin).Error
}

func (r *adminRepository) Update(admin *model.Admin) error {
	return r.db.Model(admin).Updates(admin).Error
}

func (r *adminRepository) List(page, pageSize int) ([]*model.Admin, int64, error) {
	var list []*model.Admin
	var total int64
	err := r.db.Model(&model.Admin{}).Where("is_deleted = 0").Count(&total).Error
	if err != nil {
		return nil, 0, err
	}
	err = r.db.Where("is_deleted = 0").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list).Error
	return list, total, err
}

func (r *adminRepository) Delete(id int64) error {
	return r.db.Model(&model.Admin{}).Where("id = ?", id).Update("is_deleted", 1).Error
}
