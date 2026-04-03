package model

import (
	"time"
)

// BaseModel 自定义基础模型，使用 tinyint 软删除
type BaseModel struct {
	ID        int64     `gorm:"primaryKey;column:id" json:"id"`
	CreatedAt time.Time `gorm:"column:create_time" json:"create_time"`
	UpdatedAt time.Time `gorm:"column:update_time" json:"update_time"`
	IsDeleted int8      `gorm:"column:is_deleted" json:"-"` // 0-未删除 1-已删除
}

type User struct {
	BaseModel
	Phone    string `gorm:"column:phone" json:"phone"`
	Password string `gorm:"column:password" json:"-"`
	Nickname string `gorm:"column:nickname" json:"nickname"`
	Avatar   string `gorm:"column:avatar" json:"avatar"`
	Status   int8   `gorm:"column:status" json:"status"`
}

func (User) TableName() string {
	return "t_user"
}

type UserAddress struct {
	BaseModel
	UserID        int64  `gorm:"column:user_id" json:"user_id"`
	Receiver      string `gorm:"column:receiver" json:"receiver"`
	Phone         string `gorm:"column:phone" json:"phone"`
	Province      string `gorm:"column:province" json:"province"`
	City          string `gorm:"column:city" json:"city"`
	District      string `gorm:"column:district" json:"district"`
	DetailAddress string `gorm:"column:detail_address" json:"detail_address"`
	IsDefault     int8   `gorm:"column:is_default" json:"is_default"`
}

func (UserAddress) TableName() string {
	return "t_user_address"
}

type Product struct {
	BaseModel
	Name      string  `gorm:"column:name" json:"name"`
	MainImage string  `gorm:"column:main_image" json:"main_image"`
	SubImages string  `gorm:"column:sub_images" json:"sub_images"`
	Price     float64 `gorm:"column:price" json:"price"`
	Stock     int     `gorm:"column:stock" json:"stock"`
	Detail    string  `gorm:"column:detail" json:"detail"`
	Status    int8    `gorm:"column:status" json:"status"`
}

func (Product) TableName() string {
	return "t_product"
}

type SeckillActivity struct {
	BaseModel
	ProductID      int64     `gorm:"column:product_id" json:"product_id"`
	Name           string    `gorm:"column:name" json:"name"`
	SeckillPrice   float64   `gorm:"column:seckill_price" json:"seckill_price"`
	TotalStock     int       `gorm:"column:total_stock" json:"total_stock"`
	AvailableStock int       `gorm:"column:available_stock" json:"available_stock"`
	LimitCount     int       `gorm:"column:limit_count" json:"limit_count"`
	StartTime      time.Time `gorm:"column:start_time" json:"start_time"`
	EndTime        time.Time `gorm:"column:end_time" json:"end_time"`
	Status         int8      `gorm:"column:status" json:"status"`
}

func (SeckillActivity) TableName() string {
	return "t_seckill_activity"
}

type Order struct {
	BaseModel
	OrderNo          string     `gorm:"column:order_no" json:"order_no"`
	UserID           int64      `gorm:"column:user_id" json:"user_id"`
	ActivityID       int64      `gorm:"column:activity_id" json:"activity_id"`
	ProductID        int64      `gorm:"column:product_id" json:"product_id"`
	ProductName      string     `gorm:"column:product_name" json:"product_name"`
	ProductImage     string     `gorm:"column:product_image" json:"product_image"`
	OriginalPrice    float64    `gorm:"column:original_price" json:"original_price"`
	PayPrice         float64    `gorm:"column:pay_price" json:"pay_price"`
	Receiver         string     `gorm:"column:receiver" json:"receiver"`
	ReceiverPhone    string     `gorm:"column:receiver_phone" json:"receiver_phone"`
	ReceiverAddress  string     `gorm:"column:receiver_address" json:"receiver_address"`
	Status           int8       `gorm:"column:status" json:"status"`
	
	// 👇 加标签：type=datetime;default:NULL
	PayTime          time.Time `gorm:"column:pay_time;type:datetime;default:NULL" json:"pay_time"`
	DeliveryTime     time.Time `gorm:"column:delivery_time;type:datetime;default:NULL" json:"delivery_time"`
	FinishTime       time.Time `gorm:"column:finish_time;type:datetime;default:NULL" json:"finish_time"`
	CancelTime       time.Time `gorm:"column:cancel_time;type:datetime;default:NULL" json:"cancel_time"`
	
	LogisticsCompany string     `gorm:"column:logistics_company" json:"logistics_company"`
	LogisticsNo      string     `gorm:"column:logistics_no" json:"logistics_no"`
}


func (Order) TableName() string {
	return "t_order"
}

type Admin struct {
	BaseModel
	Username string `gorm:"column:username" json:"username"`
	Password string `gorm:"column:password" json:"-"`
	RealName string `gorm:"column:real_name" json:"real_name"`
	Phone    string `gorm:"column:phone" json:"phone"`
	Status   int8   `gorm:"column:status" json:"status"`
}

func (Admin) TableName() string {
	return "t_admin"
}

type Role struct {
	BaseModel
	Name        string `gorm:"column:name" json:"name"`
	Description string `gorm:"column:description" json:"description"`
}

func (Role) TableName() string {
	return "t_role"
}

type Permission struct {
	BaseModel
	ParentID      int64  `gorm:"column:parent_id" json:"parent_id"`
	Name          string `gorm:"column:name" json:"name"`
	PermissionKey string `gorm:"column:permission_key" json:"permission_key"`
	Type          int8   `gorm:"column:type" json:"type"`
	Sort          int    `gorm:"column:sort" json:"sort"`
	Icon          string `gorm:"column:icon" json:"icon"`
	Path          string `gorm:"column:path" json:"path"`
}

func (Permission) TableName() string {
	return "t_permission"
}

type AdminRole struct {
	BaseModel
	AdminID int64 `gorm:"column:admin_id" json:"admin_id"`
	RoleID  int64 `gorm:"column:role_id" json:"role_id"`
}

func (AdminRole) TableName() string {
	return "t_admin_role"
}

type RolePermission struct {
	BaseModel
	RoleID       int64 `gorm:"column:role_id" json:"role_id"`
	PermissionID int64 `gorm:"column:permission_id" json:"permission_id"`
}

func (RolePermission) TableName() string {
	return "t_role_permission"
}
