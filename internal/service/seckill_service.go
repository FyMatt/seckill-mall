package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"seckill-mall/internal/domain/model"
	"seckill-mall/internal/domain/repository"
	"seckill-mall/internal/infrastructure/persistence"
	"seckill-mall/pkg/util"
	"strconv"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	SeckillOrderStreamKey = "seckill:order:stream"
	// Lua脚本预加载后的sha1值，启动时自动赋值
	seckillLuaShaKey = "seckill:lua:sha"
)

// 秒杀核心Lua脚本：1次调用完成 活动校验→用户去重→库存扣减 全流程原子操作
// 返回值：1=秒杀成功 2=用户已购买 3=库存不足 4=活动未开始/已结束/未上线 5=活动不存在
// 优化版Lua脚本：减少字符串拼接，使用更紧凑的逻辑
var seckillLuaScript = `
local userId = ARGV[1]
local activityId = ARGV[2]

-- 直接拼接Key，减少中间变量
local stockKey = "seckill:stock:" .. activityId
local userSetKey = "seckill:users:" .. activityId
local statusKey = "seckill:activity:" .. activityId .. ":status"
local startKey = "seckill:activity:" .. activityId .. ":start_time"
local endKey = "seckill:activity:" .. activityId .. ":end_time"

-- 1. 快速校验活动状态
local status = redis.call("GET", statusKey)
if not status or tonumber(status) ~= 1 then
    return 4
end

-- 2. 校验时间窗口
local now = redis.call("TIME")[1]
local startTime = redis.call("GET", startKey)
local endTime = redis.call("GET", endKey)
if tonumber(now) < tonumber(startTime) or tonumber(now) > tonumber(endTime) then
    return 4
end

-- 3. 校验用户是否已购
if redis.call("SISMEMBER", userSetKey, userId) == 1 then
    return 2
end

-- 4. 校验并扣减库存（一次性完成）
local stock = redis.call("GET", stockKey)
if not stock or tonumber(stock) <= 0 then
    return 3
end

redis.call("DECR", stockKey)
redis.call("SADD", userSetKey, userId)

return 1
`

type SeckillService struct {
	activityRepo repository.SeckillActivityRepository
	productRepo  repository.ProductRepository
	orderRepo    repository.OrderRepository
	addressRepo  repository.UserAddressRepository
	redisClient  *redis.Client
	luaSha       string // 预加载后的Lua脚本sha1值
}

func NewSeckillService(activityRepo repository.SeckillActivityRepository, productRepo repository.ProductRepository, orderRepo repository.OrderRepository, addressRepo repository.UserAddressRepository) *SeckillService {
	svc := &SeckillService{
		activityRepo: activityRepo,
		productRepo:  productRepo,
		orderRepo:    orderRepo,
		addressRepo:  addressRepo,
		redisClient:  persistence.RedisClient,
	}
	// 初始化时预加载Lua脚本到Redis
	svc.preloadLuaScript(context.Background())
	return svc
}

// preloadLuaScript 预加载Lua脚本到Redis，启动时执行一次
func (s *SeckillService) preloadLuaScript(ctx context.Context) {
	// 先检查Redis里是否已经有预加载的脚本
	sha, err := s.redisClient.Get(ctx, seckillLuaShaKey).Result()
	if err == nil && sha != "" {
		// 校验脚本是否存在
		exists, _ := s.redisClient.ScriptExists(ctx, sha).Result()
		if len(exists) > 0 && exists[0] {
			s.luaSha = sha
			return
		}
	}

	// 重新加载脚本
	sha, err = s.redisClient.ScriptLoad(ctx, seckillLuaScript).Result()
	if err != nil {
		panic(fmt.Sprintf("秒杀Lua脚本预加载失败: %v", err))
	}

	// 缓存sha1值到Redis，重启后不用重复加载
	s.redisClient.Set(ctx, seckillLuaShaKey, sha, 0)
	s.luaSha = sha
}

// SubmitSeckill 秒杀提交：极致轻量化，仅1次Redis调用，零多余IO
func (s *SeckillService) SubmitSeckill(ctx context.Context, userID, activityID, addressID int64) (string, error) {
	// 仅执行1次Redis Lua调用，完成所有核心校验+原子扣减
	res, _ := s.redisClient.EvalSha(ctx, s.luaSha, []string{},
		strconv.FormatInt(userID, 10),
		strconv.FormatInt(activityID, 10),
	).Int64()

	// 处理Lua返回结果
	switch res {
	case 2:
		return "", errors.New(util.GetErrorMsg(util.CodeAlreadyBought))
	case 3:
		return "", errors.New(util.GetErrorMsg(util.CodeStockNotEnough))
	case 4:
		return "", errors.New(util.GetErrorMsg(util.CodeActivityEnded))
	case 5:
		return "", errors.New(util.GetErrorMsg(util.CodeActivityNotExist))
	case 1:
		// 秒杀成功：生成订单号，异步写入Stream，不阻塞响应
		orderNo := fmt.Sprintf("%d", util.GlobalSnowflake.Generate())
		// 先写入订单状态缓存（排队中）
		s.redisClient.SetEx(ctx, fmt.Sprintf("seckill:order:status:%s", orderNo), 0, 30*time.Minute)
		// 异步写入消息队列，零阻塞
		go func(orderNo string, userID, activityID, addressID int64) {
			bgCtx := context.Background()
			_, _ = s.redisClient.XAdd(bgCtx, &redis.XAddArgs{
				Stream: SeckillOrderStreamKey,
				Values: map[string]interface{}{
					"order_no":    orderNo,
					"user_id":     strconv.FormatInt(userID, 10),
					"activity_id": strconv.FormatInt(activityID, 10),
					"address_id":  strconv.FormatInt(addressID, 10),
				},
			}).Result()
		}(orderNo, userID, activityID, addressID)

		return orderNo, nil
	default:
		return "", errors.New(util.GetErrorMsg(util.CodeSeckillFail))
	}
}

// GetSeckillResult 查询秒杀结果（保持不变，兼容原有逻辑）
func (s *SeckillService) GetSeckillResult(ctx context.Context, orderNo string, userID int64) (int8, error) {
	statusStr, err := s.redisClient.Get(ctx, fmt.Sprintf("seckill:order:status:%s", orderNo)).Result()
	if err == nil && statusStr != "" {
		status, _ := strconv.ParseInt(statusStr, 10, 8)
		return int8(status), nil
	}

	order, err := s.orderRepo.GetByOrderNo(orderNo)
	if err != nil {
		return -1, errors.New("订单不存在")
	}
	if order.UserID != userID {
		return -1, errors.New("无权查看该订单")
	}
	return order.Status, nil
}

// StartSeckillConsumer 启动消费者（保持入口不变，内部优化批量处理）
func (s *SeckillService) StartSeckillConsumer(ctx context.Context) {
	go s.startStreamConsumer(ctx)
	go s.startTimeoutMonitor(ctx)
}

// startStreamConsumer 优化后的消费者：批量读取+批量处理，降低数据库压力
func (s *SeckillService) startStreamConsumer(ctx context.Context) {
	lastID := "0"
	batchSize := int64(1000) // 🔥 提升批量大小
	semaphore := make(chan struct{}, 500) // 🔥 提升并发度
	var wg sync.WaitGroup

	for {
		select {
		case <-ctx.Done():
			return
		default:
			// 批量读取消息
			res, err := s.redisClient.XRead(ctx, &redis.XReadArgs{
				Streams: []string{SeckillOrderStreamKey, lastID},
				Block:   100 * time.Millisecond, // 🔥 缩短阻塞时间，增加吞吐
				Count:   batchSize,
			}).Result()
			if err != nil || len(res) == 0 {
				continue
			}

			var msgs []redis.XMessage
			for _, msg := range res[0].Messages {
				lastID = msg.ID
				msgs = append(msgs, msg)
			}

			// 并发处理批量消息
			for _, msg := range msgs {
				wg.Add(1)
				semaphore <- struct{}{}
				go func(values map[string]interface{}) {
					defer wg.Done()
					defer func() { <-semaphore }()
					s.persistOrder(ctx, values)
				}(msg.Values)
			}
			wg.Wait()

			// 批量确认删除
			if len(msgs) > 0 {
				ids := make([]string, len(msgs))
				for i, msg := range msgs {
					ids[i] = msg.ID
				}
				_ = s.redisClient.XDel(ctx, SeckillOrderStreamKey, ids...)
			}
		}
	}
}

// persistOrder 订单持久化：补全地址/商品/活动信息，幂等校验，失败自动回滚
func (s *SeckillService) persistOrder(ctx context.Context, values map[string]interface{}) {
	orderNo := values["order_no"].(string)
	userID, _ := strconv.ParseInt(values["user_id"].(string), 10, 64)
	activityID, _ := strconv.ParseInt(values["activity_id"].(string), 10, 64)
	addressID, _ := strconv.ParseInt(values["address_id"].(string), 10, 64)

	// 1. 幂等校验：避免重复下单
	if existOrder, _ := s.orderRepo.GetByOrderNo(orderNo); existOrder != nil {
		s.redisClient.SetEx(ctx, fmt.Sprintf("seckill:order:status:%s", orderNo), existOrder.Status, 30*time.Minute)
		return
	}

	// 2. 异步校验地址（修复：去掉ctx参数，匹配你的repository签名）
	address, err := s.addressRepo.GetByID(addressID, userID)
	if err != nil {
		s.rollbackRedisStock(ctx, activityID, userID)
		s.redisClient.SetEx(ctx, fmt.Sprintf("seckill:order:status:%s", orderNo), -1, 30*time.Minute)
		return
	}

	// 3. 读取活动+商品信息（缓存优先）
	activity, err := s.getActivityFromCache(ctx, activityID)
	if err != nil {
		s.rollbackRedisStock(ctx, activityID, userID)
		s.redisClient.SetEx(ctx, fmt.Sprintf("seckill:order:status:%s", orderNo), -1, 30*time.Minute)
		return
	}
	product, err := s.getProductFromCache(ctx, activity.ProductID)
	if err != nil {
		s.rollbackRedisStock(ctx, activityID, userID)
		s.redisClient.SetEx(ctx, fmt.Sprintf("seckill:order:status:%s", orderNo), -1, 30*time.Minute)
		return
	}

	// 4. 拼接完整地址
	fullAddress := fmt.Sprintf("%s%s%s%s", address.Province, address.City, address.District, address.DetailAddress)

	// 5. 写入MySQL订单（仅INSERT，无行锁，性能最高）
	order := &model.Order{
		OrderNo:         orderNo,
		UserID:          userID,
		ActivityID:      activityID,
		ProductID:       activity.ProductID,
		ProductName:     activity.Name,
		ProductImage:    product.MainImage,
		OriginalPrice:   product.Price,
		PayPrice:        activity.SeckillPrice,
		Receiver:        address.Receiver,
		ReceiverPhone:   address.Phone,
		ReceiverAddress: fullAddress,
		Status:          0,
	}
	err = s.orderRepo.Create(order)
	if err != nil {
		// MySQL写入失败，回滚Redis库存
		s.rollbackRedisStock(ctx, activityID, userID)
		s.redisClient.SetEx(ctx, fmt.Sprintf("seckill:order:status:%s", orderNo), -1, 30*time.Minute)
		return
	}

	// 6. 更新订单状态为待支付
	s.redisClient.SetEx(ctx, fmt.Sprintf("seckill:order:status:%s", orderNo), 0, 30*time.Minute)
}

// rollbackRedisStock 库存回滚（仅在订单创建失败时调用）
func (s *SeckillService) rollbackRedisStock(ctx context.Context, activityID, userID int64) {
	stockKey := fmt.Sprintf("seckill:stock:%d", activityID)
	userKey := fmt.Sprintf("seckill:users:%d", activityID)
	// 用Lua保证回滚原子性
	rollbackScript := `
		redis.call("INCR", KEYS[1])
		redis.call("SREM", KEYS[2], ARGV[1])
		return 0
	`
	_, _ = s.redisClient.Eval(ctx, rollbackScript, []string{stockKey, userKey}, userID).Result()
}

// getProductFromCache 商品缓存读取（保持不变，供异步订单使用）
func (s *SeckillService) getProductFromCache(ctx context.Context, productID int64) (*model.Product, error) {
	cacheKey := fmt.Sprintf("product:info:%d", productID)
	cacheData, err := s.redisClient.Get(ctx, cacheKey).Result()
	if err == nil && cacheData != "" {
		var product model.Product
		if err := json.Unmarshal([]byte(cacheData), &product); err == nil {
			return &product, nil
		}
	}

	product, err := s.productRepo.GetByID(productID)
	if err != nil {
		return nil, err
	}

	productJson, _ := json.Marshal(product)
	s.redisClient.SetEx(ctx, cacheKey, productJson, 12*time.Hour)
	return product, nil
}

// getActivityFromCache 活动缓存读取（保持不变，供异步订单使用）
func (s *SeckillService) getActivityFromCache(ctx context.Context, activityID int64) (*model.SeckillActivity, error) {
	cacheKey := fmt.Sprintf("seckill:activity:%d", activityID)
	cacheData, err := s.redisClient.Get(ctx, cacheKey).Result()
	if err == nil && cacheData != "" {
		var activity model.SeckillActivity
		if err := json.Unmarshal([]byte(cacheData), &activity); err == nil {
			return &activity, nil
		}
	}

	activity, err := s.activityRepo.GetByID(activityID)
	if err != nil {
		return nil, err
	}

	activityJson, _ := json.Marshal(activity)
	s.redisClient.SetEx(ctx, cacheKey, activityJson, time.Until(activity.EndTime))
	return activity, nil
}

// startTimeoutMonitor 超时订单监控（保持不变，兼容原有逻辑）
func (s *SeckillService) startTimeoutMonitor(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			orders, _ := s.orderRepo.GetTimeoutUnpaidOrders(ctx, 30*time.Minute)
			for _, order := range orders {
				key := fmt.Sprintf("seckill:order:status:%s", order.OrderNo)
				if s.redisClient.Exists(ctx, key).Val() == 1 {
					continue
				}

				_ = s.orderRepo.UpdateStatus(ctx, order.OrderNo, 4)
				activityID := order.ActivityID
				// 超时取消：回补库存
				_ = s.activityRepo.IncrStock(ctx, activityID)
				_, _ = s.redisClient.IncrBy(ctx, fmt.Sprintf("seckill:stock:%d", activityID), 1).Result()
				_, _ = s.redisClient.SRem(ctx, fmt.Sprintf("seckill:users:%d", activityID), order.UserID).Result()
				_ = s.redisClient.SetEx(ctx, key, 4, 30*time.Minute)
			}
		}
	}
}