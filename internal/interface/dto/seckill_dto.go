package dto

import "time"

type CreateSeckillActivityReq struct {
	ProductID    int64     `json:"product_id" binding:"required"`
	Name         string    `json:"name" binding:"required"`
	SeckillPrice float64   `json:"seckill_price" binding:"required,gt=0"`
	TotalStock   int       `json:"total_stock" binding:"required,gt=0"`
	LimitCount   int       `json:"limit_count" binding:"required,gt=0"`
	StartTime    time.Time `json:"start_time" binding:"required"`
	EndTime      time.Time `json:"end_time" binding:"required"`
}

type UpdateSeckillActivityReq struct {
	ID           int64     `json:"id" binding:"required"`
	Name         string    `json:"name" binding:"required"`
	SeckillPrice float64   `json:"seckill_price" binding:"required,gt=0"`
	TotalStock   int       `json:"total_stock" binding:"required,gt=0"`
	LimitCount   int       `json:"limit_count" binding:"required,gt=0"`
	StartTime    time.Time `json:"start_time" binding:"required"`
	EndTime      time.Time `json:"end_time" binding:"required"`
}

type ActivityOperateReq struct {
	ID int64 `json:"id" binding:"required"`
}
