package service

import (
	"context"
	"errors"
	"encoding/json"
	"fmt"
	"seckill-mall/internal/domain/model"
	"seckill-mall/internal/domain/repository"
	"seckill-mall/internal/infrastructure/persistence"
	"seckill-mall/pkg/util"
	"time"

	"github.com/redis/go-redis/v9"
)

type SeckillActivityService struct {
	activityRepo repository.SeckillActivityRepository
	productRepo  repository.ProductRepository
	redisClient  *redis.Client
}

func NewSeckillActivityService(activityRepo repository.SeckillActivityRepository, productRepo repository.ProductRepository) *SeckillActivityService {
	return &SeckillActivityService{
		activityRepo: activityRepo,
		productRepo:  productRepo,
		redisClient:  persistence.RedisClient,
	}
}

func (s *SeckillActivityService) CreateActivity(ctx context.Context, productID int64, name string, seckillPrice float64, totalStock int, limitCount int, startTime, endTime time.Time) error {
	product, err := s.productRepo.GetByID(productID)
	if err != nil {
		return errors.New(util.GetErrorMsg(util.CodeProductNotExist))
	}
	if product.Status == 0 {
		return errors.New(util.GetErrorMsg(util.CodeProductOffline))
	}

	if endTime.Before(startTime) {
		return errors.New("活动结束时间不能早于开始时间")
	}
	if startTime.Before(time.Now()) {
		return errors.New("活动开始时间不能早于当前时间")
	}

	if totalStock <= 0 || totalStock > product.Stock {
		return errors.New("活动库存不能小于等于0，且不能超过商品总库存")
	}

	activity := &model.SeckillActivity{
		ProductID:      productID,
		Name:           name,
		SeckillPrice:   seckillPrice,
		TotalStock:     totalStock,
		AvailableStock: totalStock,
		LimitCount:     limitCount,
		StartTime:      startTime,
		EndTime:        endTime,
		Status:         0,
	}
	return s.activityRepo.Create(activity)
}

func (s *SeckillActivityService) UpdateActivity(ctx context.Context, id int64, name string, seckillPrice float64, totalStock int, limitCount int, startTime, endTime time.Time) error {
	activity, err := s.activityRepo.GetByID(id)
	if err != nil {
		return errors.New(util.GetErrorMsg(util.CodeActivityNotExist))
	}

	if activity.Status != 0 {
		return errors.New("仅未上线的活动可修改")
	}

	if endTime.Before(startTime) {
		return errors.New("活动结束时间不能早于开始时间")
	}
	if startTime.Before(time.Now()) {
		return errors.New("活动开始时间不能早于当前时间")
	}

	product, err := s.productRepo.GetByID(activity.ProductID)
	if err != nil {
		return errors.New(util.GetErrorMsg(util.CodeProductNotExist))
	}
	if totalStock <= 0 || totalStock > product.Stock {
		return errors.New("活动库存不能小于等于0，且不能超过商品总库存")
	}

	activity.Name = name
	activity.SeckillPrice = seckillPrice
	activity.TotalStock = totalStock
	activity.AvailableStock = totalStock
	activity.LimitCount = limitCount
	activity.StartTime = startTime
	activity.EndTime = endTime

	return s.activityRepo.Update(activity)
}

// WarmUpActivity 优化后的预热逻辑：拆分核心校验字段到独立Key，供Lua快速读取
func (s *SeckillActivityService) WarmUpActivity(ctx context.Context, id int64) error {
	activity, err := s.activityRepo.GetByID(id)
	if err != nil {
		return errors.New(util.GetErrorMsg(util.CodeActivityNotExist))
	}
	if activity.Status != 0 {
		return errors.New("仅未上线的活动可预热")
	}
	if activity.StartTime.Before(time.Now()) {
		return errors.New("活动已开始，无法预热")
	}

	// 核心Key定义
	stockKey := fmt.Sprintf("seckill:stock:%d", id)
	usersKey := fmt.Sprintf("seckill:users:%d", id)
	activityKey := fmt.Sprintf("seckill:activity:%d", id)
	// 新增：拆分核心校验字段独立Key
	activityStatusKey := fmt.Sprintf("seckill:activity:%d:status", id)
	activityStartTimeKey := fmt.Sprintf("seckill:activity:%d:start_time", id)
	activityEndTimeKey := fmt.Sprintf("seckill:activity:%d:end_time", id)

	// 使用Pipeline批量写入，减少RTT
	pipe := s.redisClient.Pipeline()
	// 1. 预热库存
	pipe.Set(ctx, stockKey, activity.AvailableStock, time.Until(activity.EndTime))
	// 2. 预热活动完整信息
	activityJson, _ := json.Marshal(activity)
	pipe.Set(ctx, activityKey, activityJson, time.Until(activity.EndTime))
	// 3. 新增：预热活动核心校验字段（Lua专用）
	pipe.Set(ctx, activityStatusKey, activity.Status, time.Until(activity.EndTime))
	pipe.Set(ctx, activityStartTimeKey, activity.StartTime.Unix(), time.Until(activity.EndTime))
	pipe.Set(ctx, activityEndTimeKey, activity.EndTime.Unix(), time.Until(activity.EndTime))
	// 4. 清空已购用户集合
	pipe.Del(ctx, usersKey)

	// 批量执行
	_, err = pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("活动预热失败: %w", err)
	}

	return nil
}

// OnlineActivity 优化后的上线逻辑：同步更新Redis里的活动状态，保证Lua校验正确
func (s *SeckillActivityService) OnlineActivity(ctx context.Context, id int64) error {
	activity, err := s.activityRepo.GetByID(id)
	if err != nil {
		return errors.New(util.GetErrorMsg(util.CodeActivityNotExist))
	}
	if activity.Status != 0 {
		return errors.New("仅未上线的活动可上线")
	}

	stockKey := fmt.Sprintf("seckill:stock:%d", id)
	exists, err := s.redisClient.Exists(ctx, stockKey).Result()
	if err != nil || exists == 0 {
		return errors.New("活动未预热，无法上线")
	}

	// 1. 更新数据库状态为已上线
	err = s.activityRepo.UpdateStatus(id, 1)
	if err != nil {
		return err
	}

	// 2. 重新查询最新活动数据
	activity, err = s.activityRepo.GetByID(id)
	if err != nil {
		return err
	}

	// 3. 批量更新Redis缓存（Pipeline）
	activityKey := fmt.Sprintf("seckill:activity:%d", id)
	activityStatusKey := fmt.Sprintf("seckill:activity:%d:status", id)
	activityJson, _ := json.Marshal(activity)

	pipe := s.redisClient.Pipeline()
	pipe.Set(ctx, activityKey, activityJson, time.Until(activity.EndTime))
	pipe.Set(ctx, activityStatusKey, activity.Status, time.Until(activity.EndTime))
	_, err = pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("更新Redis活动状态失败: %w", err)
	}

	return nil
}

func (s *SeckillActivityService) OfflineActivity(ctx context.Context, id int64) error {
	activity, err := s.activityRepo.GetByID(id)
	if err != nil {
		return errors.New(util.GetErrorMsg(util.CodeActivityNotExist))
	}
	if activity.Status == 2 {
		return errors.New("已结束的活动无法下线")
	}

	err = s.activityRepo.UpdateStatus(id, 2)
	if err != nil {
		return err
	}

	// 下线时清空所有活动相关缓存
	stockKey := fmt.Sprintf("seckill:stock:%d", id)
	usersKey := fmt.Sprintf("seckill:users:%d", id)
	activityKey := fmt.Sprintf("seckill:activity:%d", id)
	activityStatusKey := fmt.Sprintf("seckill:activity:%d:status", id)
	activityStartTimeKey := fmt.Sprintf("seckill:activity:%d:start_time", id)
	activityEndTimeKey := fmt.Sprintf("seckill:activity:%d:end_time", id)

	s.redisClient.Del(ctx, stockKey, usersKey, activityKey, activityStatusKey, activityStartTimeKey, activityEndTimeKey)

	return nil
}

func (s *SeckillActivityService) GetActivityDetail(ctx context.Context, id int64) (*model.SeckillActivity, error) {
	activity, err := s.activityRepo.GetByID(id)
	if err != nil {
		return nil, errors.New(util.GetErrorMsg(util.CodeActivityNotExist))
	}
	return activity, nil
}

func (s *SeckillActivityService) GetActivityList(ctx context.Context, page, pageSize int, status int8) ([]*model.SeckillActivity, int64, error) {
	return s.activityRepo.List(page, pageSize, status)
}