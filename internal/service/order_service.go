package service

import (
	"context"
	"errors"
	"fmt"
	"seckill-mall/internal/domain/model"
	"seckill-mall/internal/domain/repository"
	"seckill-mall/pkg/util"

	"github.com/redis/go-redis/v9"
)

type OrderService struct {
	orderRepo  repository.OrderRepository
	activityRepo repository.SeckillActivityRepository
	redisClient *redis.Client // ✅ 新增：添加Redis客户端
}

// ✅ 修复：构造函数新增 redisClient 参数
func NewOrderService(
	orderRepo repository.OrderRepository,
	activityRepo repository.SeckillActivityRepository,
	redisClient *redis.Client,
) *OrderService {
	return &OrderService{
		orderRepo:   orderRepo,
		activityRepo: activityRepo,
		redisClient:  redisClient, // ✅ 赋值
	}
}

func (s *OrderService) GetOrderDetail(ctx context.Context, id, userID int64) (*model.Order, error) {
	order, err := s.orderRepo.GetByID(id, userID)
	if err != nil {
		return nil, errors.New(util.GetErrorMsg(util.CodeOrderNotExist))
	}
	return order, nil
}

func (s *OrderService) GetOrderList(ctx context.Context, userID int64, status int8, page, pageSize int) ([]*model.Order, int64, error) {
	return s.orderRepo.GetUserOrderList(userID, status, page, pageSize)
}

func (s *OrderService) PayOrder(ctx context.Context, orderNo string, userID int64) error {
	order, err := s.orderRepo.GetByOrderNo(orderNo)
	if err != nil {
		return errors.New(util.GetErrorMsg(util.CodeOrderNotExist))
	}
	if order.UserID != userID {
		return errors.New(util.GetErrorMsg(util.CodeNoPermission))
	}
	if order.Status != 0 {
		return errors.New(util.GetErrorMsg(util.CodeOrderStatusError))
	}

	return s.orderRepo.PaySuccess(orderNo)
}

// 取消订单（修复Redis调用）
func (s *OrderService) CancelOrder(ctx context.Context, orderNo string, userID int64) error {
	order, err := s.orderRepo.GetByOrderNo(orderNo)
	if err != nil || order.UserID != userID || order.Status != 0 {
		return errors.New("订单无法取消")
	}

	// 更新订单状态为已取消
	err = s.orderRepo.UpdateStatus(ctx, orderNo, 4)
	if err != nil {
		return err
	}

	// ✅ 修复：回补库存 + 清空购买资格（现在可正常调用）
	activityID := order.ActivityID
	stockKey := fmt.Sprintf("seckill:stock:%d", activityID)
	userKey := fmt.Sprintf("seckill:users:%d", activityID)

	s.activityRepo.IncrStock(ctx, activityID)
	s.redisClient.Incr(ctx, stockKey) // ✅ 修复：删除多余参数
	s.redisClient.SRem(ctx, userKey, userID)

	return nil
}

