package persistence

import (
	"context"
	"fmt"
	"time"
	"seckill-mall/pkg/config"
	"seckill-mall/pkg/logger"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

var RedisClient *redis.Client

func InitRedis(cfg *config.RedisConfig) error {
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Password: cfg.Password,
		DB:       cfg.DB,
		PoolSize:     cfg.PoolSize,     // 连接池大小
        MinIdleConns: cfg.MinIdleConns, // 最小空闲连接
        DialTimeout:  5 * time.Second,  // 连接超时
        ReadTimeout:  1 * time.Second,  // 读超时
        WriteTimeout: 1 * time.Second,  // 写超时
	})

	_, err := client.Ping(context.Background()).Result()
	if err != nil {
		return fmt.Errorf("连接Redis失败: %w", err)
	}

	RedisClient = client
	logger.Info("Redis初始化成功", zap.String("host", cfg.Host), zap.Int("port", cfg.Port))
	return nil
}
