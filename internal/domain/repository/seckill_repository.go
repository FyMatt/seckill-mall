package repository

import (
	"context"
	"seckill-mall/internal/domain/model"
)

type SeckillActivityRepository interface {
	GetByID(id int64) (*model.SeckillActivity, error)
	Create(activity *model.SeckillActivity) error
	Update(activity *model.SeckillActivity) error
	List(page, pageSize int, status int8) ([]*model.SeckillActivity, int64, error)
	UpdateStatus(id int64, status int8) error
	UpdateStock(id int64, stock int) error

	// 扣减库存
	DeductStock(ctx context.Context, activityID int64) error
	// 增加库存
	IncrStock(ctx context.Context, activityID int64) error
}
