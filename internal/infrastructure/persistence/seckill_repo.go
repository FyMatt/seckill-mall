package persistence

import (
	"context"
	"seckill-mall/internal/domain/model"
	"seckill-mall/internal/domain/repository"

	"gorm.io/gorm"
)

type seckillActivityRepository struct {
	db *gorm.DB
}

func NewSeckillActivityRepository() repository.SeckillActivityRepository {
	return &seckillActivityRepository{db: DB}
}

func (r *seckillActivityRepository) GetByID(id int64) (*model.SeckillActivity, error) {
	var activity model.SeckillActivity
	err := r.db.Where("id = ? AND is_deleted = 0", id).First(&activity).Error
	if err != nil {
		return nil, err
	}
	return &activity, nil
}

func (r *seckillActivityRepository) Create(activity *model.SeckillActivity) error {
	return r.db.Create(activity).Error
}

func (r *seckillActivityRepository) Update(activity *model.SeckillActivity) error {
	return r.db.Model(activity).Updates(activity).Error
}

func (r *seckillActivityRepository) List(page, pageSize int, status int8) ([]*model.SeckillActivity, int64, error) {
	var list []*model.SeckillActivity
	var total int64

	db := r.db.Model(&model.SeckillActivity{}).Where("is_deleted = 0")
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

func (r *seckillActivityRepository) UpdateStatus(id int64, status int8) error {
	return r.db.Model(&model.SeckillActivity{}).Where("id = ?", id).Update("status", status).Error
}

func (r *seckillActivityRepository) UpdateStock(id int64, stock int) error {
	return r.db.Model(&model.SeckillActivity{}).Where("id = ?", id).Update("available_stock", stock).Error
}

func (r *seckillActivityRepository) DeductStock(ctx context.Context, activityID int64) error {
	return r.db.WithContext(ctx).Model(&model.SeckillActivity{}).
		Where("id = ?", activityID).
		UpdateColumn("available_stock", gorm.Expr("available_stock - 1")).Error
}

func (r *seckillActivityRepository) IncrStock(ctx context.Context, activityID int64) error {
	return r.db.WithContext(ctx).Model(&model.SeckillActivity{}).
		Where("id = ?", activityID).
		UpdateColumn("available_stock", gorm.Expr("available_stock + 1")).Error
}
