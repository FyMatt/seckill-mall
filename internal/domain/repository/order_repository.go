package repository

import (
	"context"
	"time"
	"seckill-mall/internal/domain/model"
)

type OrderRepository interface {
	Create(order *model.Order) error
	GetByOrderNo(orderNo string) (*model.Order, error)
	GetByID(id int64, userID int64) (*model.Order, error)
	GetUserOrderList(userID int64, status int8, page, pageSize int) ([]*model.Order, int64, error)
	// 获取超时未支付订单
	GetTimeoutUnpaidOrders(ctx context.Context, duration time.Duration) ([]*model.Order, error)
	// 更新订单状态
	UpdateStatus(ctx context.Context, orderNo string, status int8) error
	PaySuccess(orderNo string) error
}
