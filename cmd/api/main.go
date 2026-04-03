package main

import (
	"context"
	"fmt"
	"seckill-mall/internal/infrastructure/persistence"
	"seckill-mall/internal/interface/http"
	"seckill-mall/internal/interface/middleware"
	"seckill-mall/internal/service"
	"seckill-mall/pkg/config"
	"seckill-mall/pkg/logger"
	"seckill-mall/pkg/util"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	if err := config.LoadConfig("configs/dev.yaml"); err != nil {
		fmt.Printf("加载配置文件失败: %v\n", err)
		return
	}

	if err := logger.InitLogger(&config.GlobalConfig.Log); err != nil {
		fmt.Printf("初始化日志失败: %v\n", err)
		return
	}
	defer logger.Logger.Sync()

	if err := util.InitSnowflake(1); err != nil {
		logger.Fatal("初始化雪花算法失败", zap.Error(err))
		return
	}

	if err := persistence.InitMySQL(&config.GlobalConfig.MySQL); err != nil {
		logger.Fatal("初始化MySQL失败", zap.Error(err))
		return
	}

	if err := persistence.InitRedis(&config.GlobalConfig.Redis); err != nil {
		logger.Fatal("初始化Redis失败", zap.Error(err))
		return
	}

	adminRepo := persistence.NewAdminRepository()
	roleRepo := persistence.NewRoleRepository()
	permissionRepo := persistence.NewPermissionRepository()
	productRepo := persistence.NewProductRepository()
	activityRepo := persistence.NewSeckillActivityRepository()
	userRepo := persistence.NewUserRepository()
	addressRepo := persistence.NewUserAddressRepository()
	orderRepo := persistence.NewOrderRepository()

	authService := service.NewAuthService(adminRepo, roleRepo)
	adminService := service.NewAdminService(adminRepo, roleRepo)
	roleService := service.NewRoleService(roleRepo)
	permissionService := service.NewPermissionService(permissionRepo)
	productService := service.NewProductService(productRepo)
	activityService := service.NewSeckillActivityService(activityRepo, productRepo)
	userService := service.NewUserService(userRepo)
	addressService := service.NewUserAddressService(addressRepo)
	orderService := service.NewOrderService(orderRepo, activityRepo, persistence.RedisClient)
	seckillService := service.NewSeckillService(activityRepo, productRepo, orderRepo, addressRepo)

	seckillService.StartSeckillConsumer(context.Background())

	gin.SetMode(config.GlobalConfig.Server.RunMode)
	r := gin.Default()

	r.Use(middleware.Cors())
	// r.Use(middleware.Logger())

	r.GET("/health", func(c *gin.Context) {
		util.Success(c, map[string]string{
			"status": "ok",
			"name":   config.GlobalConfig.Server.Name,
		})
	})

	http.RegisterRouter(r, authService, adminService, roleService, permissionService, productService, activityService, userService, addressService, orderService, seckillService)

	addr := fmt.Sprintf(":%d", config.GlobalConfig.Server.Port)
	logger.Info("服务启动成功", zap.String("addr", addr))
	if err := r.Run(addr); err != nil {
		logger.Fatal("服务启动失败", zap.Error(err))
	}
}
