package persistence

import (
	"seckill-mall/internal/domain/model"
	"seckill-mall/internal/domain/repository"
	"time"
	"context"

	"gorm.io/gorm"
)

type orderRepository struct {
	db *gorm.DB
}

func NewOrderRepository() repository.OrderRepository {
	return &orderRepository{db: DB}
}

func (r *orderRepository) Create(order *model.Order) error {
	return r.db.Create(order).Error
}

func (r *orderRepository) GetByOrderNo(orderNo string) (*model.Order, error) {
	var order model.Order
	err := r.db.Where("order_no = ? AND is_deleted = 0", orderNo).First(&order).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *orderRepository) GetByID(id int64, userID int64) (*model.Order, error) {
	var order model.Order
	err := r.db.Where("id = ? AND user_id = ? AND is_deleted = 0", id, userID).First(&order).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *orderRepository) GetUserOrderList(userID int64, status int8, page, pageSize int) ([]*model.Order, int64, error) {
	var list []*model.Order
	var total int64

	db := r.db.Model(&model.Order{}).Where("user_id = ? AND is_deleted = 0", userID)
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

func (r *orderRepository) GetTimeoutUnpaidOrders(ctx context.Context, duration time.Duration) ([]*model.Order, error) {
	var orders []*model.Order
	err := r.db.WithContext(ctx).
		Model(&model.Order{}).
		Where("status = 0 AND create_time < ?", time.Now().Add(-duration)).
		Find(&orders).Error
	return orders, err
}

func (r *orderRepository) UpdateStatus(ctx context.Context, orderNo string, status int8) error {
	return r.db.WithContext(ctx).
		Model(&model.Order{}).
		Where("order_no = ?", orderNo).
		Update("status", status).Error
}

func (r *orderRepository) PaySuccess(orderNo string) error {
	return r.db.Model(&model.Order{}).Where("order_no = ?", orderNo).Updates(map[string]interface{}{
		"status":   1,
		"pay_time": time.Now(),
	}).Error
}
