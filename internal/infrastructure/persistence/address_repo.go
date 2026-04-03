package persistence

import (
	"seckill-mall/internal/domain/model"
	"seckill-mall/internal/domain/repository"

	"gorm.io/gorm"
)

type userAddressRepository struct {
	db *gorm.DB
}

func NewUserAddressRepository() repository.UserAddressRepository {
	return &userAddressRepository{db: DB}
}

func (r *userAddressRepository) GetList(userID int64) ([]*model.UserAddress, error) {
	var list []*model.UserAddress
	err := r.db.Where("user_id = ? AND is_deleted = 0", userID).Order("is_default DESC, create_time DESC").Find(&list).Error
	return list, err
}

func (r *userAddressRepository) GetByID(id int64, userID int64) (*model.UserAddress, error) {
	var address model.UserAddress
	err := r.db.Where("id = ? AND user_id = ? AND is_deleted = 0", id, userID).First(&address).Error
	if err != nil {
		return nil, err
	}
	return &address, nil
}

func (r *userAddressRepository) Create(address *model.UserAddress) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if address.IsDefault == 1 {
			if err := tx.Model(&model.UserAddress{}).Where("user_id = ?", address.UserID).Update("is_default", 0).Error; err != nil {
				return err
			}
		}
		return tx.Create(address).Error
	})
}

func (r *userAddressRepository) Update(address *model.UserAddress) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if address.IsDefault == 1 {
			if err := tx.Model(&model.UserAddress{}).Where("user_id = ?", address.UserID).Update("is_default", 0).Error; err != nil {
				return err
			}
		}
		return tx.Model(address).Updates(address).Error
	})
}

func (r *userAddressRepository) Delete(id int64, userID int64) error {
	return r.db.Model(&model.UserAddress{}).Where("id = ? AND user_id = ?", id, userID).Update("is_deleted", 1).Error
}

func (r *userAddressRepository) CancelDefault(userID int64) error {
	return r.db.Model(&model.UserAddress{}).Where("user_id = ?", userID).Update("is_default", 0).Error
}
