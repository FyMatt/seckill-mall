package http

import (
	"seckill-mall/internal/interface/http/admin"
	"seckill-mall/internal/interface/http/user"
	"seckill-mall/internal/interface/middleware"
	"seckill-mall/internal/service"

	"github.com/gin-gonic/gin"
)

func RegisterRouter(r *gin.Engine,
	authService *service.AuthService,
	adminService *service.AdminService,
	roleService *service.RoleService,
	permissionService *service.PermissionService,
	productService *service.ProductService,
	activityService *service.SeckillActivityService,
	userService *service.UserService,
	addressService *service.UserAddressService,
	orderService *service.OrderService,
	seckillService *service.SeckillService,
) {
	adminGroup := r.Group("/admin/v1")
	{
		authHandler := admin.NewAuthHandler(authService)
		adminGroup.POST("/auth/login", authHandler.Login)

		adminAuthGroup := adminGroup.Group("")
		adminAuthGroup.Use(middleware.JWTAuth(), middleware.AdminAuth())
		{
			adminAuthGroup.GET("/auth/permission", authHandler.GetPermission)

			adminHandler := admin.NewAdminHandler(adminService)
			adminAuthGroup.POST("/admin/create", adminHandler.Create)
			adminAuthGroup.PUT("/admin/update", adminHandler.Update)
			adminAuthGroup.GET("/admin/list", adminHandler.List)
			adminAuthGroup.DELETE("/admin/:id", adminHandler.Delete)

			roleHandler := admin.NewRoleHandler(roleService)
			adminAuthGroup.POST("/role/create", roleHandler.Create)
			adminAuthGroup.PUT("/role/update", roleHandler.Update)
			adminAuthGroup.GET("/role/list", roleHandler.List)
			adminAuthGroup.DELETE("/role/:id", roleHandler.Delete)
			adminAuthGroup.POST("/role/bind-permission", roleHandler.BindPermission)
			adminAuthGroup.GET("/role/:id/permission", roleHandler.GetPermission)

			permissionHandler := admin.NewPermissionHandler(permissionService)
			adminAuthGroup.POST("/permission/create", permissionHandler.Create)
			adminAuthGroup.PUT("/permission/update", permissionHandler.Update)
			adminAuthGroup.GET("/permission/tree", permissionHandler.Tree)
			adminAuthGroup.DELETE("/permission/:id", permissionHandler.Delete)

			productHandler := admin.NewProductHandler(productService)
			adminAuthGroup.POST("/product/create", productHandler.Create)
			adminAuthGroup.PUT("/product/update", productHandler.Update)
			adminAuthGroup.GET("/product/:id", productHandler.Detail)
			adminAuthGroup.GET("/product/list", productHandler.List)
			adminAuthGroup.POST("/product/status", productHandler.UpdateStatus)

			seckillHandler := admin.NewSeckillHandler(activityService)
			adminAuthGroup.POST("/seckill/create", seckillHandler.Create)
			adminAuthGroup.PUT("/seckill/update", seckillHandler.Update)
			adminAuthGroup.POST("/seckill/warmup", seckillHandler.WarmUp)
			adminAuthGroup.POST("/seckill/online", seckillHandler.Online)
			adminAuthGroup.POST("/seckill/offline", seckillHandler.Offline)
			adminAuthGroup.GET("/seckill/:id", seckillHandler.Detail)
			adminAuthGroup.GET("/seckill/list", seckillHandler.List)
		}
	}

	apiGroup := r.Group("/api/v1")
	{
		userHandler := user.NewUserHandler(userService, addressService)
		mallHandler := user.NewMallHandler(productService, activityService)
		apiGroup.POST("/user/register", userHandler.Register)
		apiGroup.POST("/user/login", userHandler.Login)
		apiGroup.GET("/product/list", mallHandler.ProductList)
		apiGroup.GET("/product/:id", mallHandler.ProductDetail)
		apiGroup.GET("/seckill/list", mallHandler.ActivityList)
		apiGroup.GET("/seckill/:id", mallHandler.ActivityDetail)

		authApiGroup := apiGroup.Group("")
		authApiGroup.Use(middleware.JWTAuth())
		{
			authApiGroup.GET("/user/info", userHandler.GetUserInfo)
			authApiGroup.GET("/user/address/list", userHandler.GetAddressList)
			authApiGroup.POST("/user/address/create", userHandler.CreateAddress)
			authApiGroup.PUT("/user/address/update", userHandler.UpdateAddress)
			authApiGroup.DELETE("/user/address/:id", userHandler.DeleteAddress)

			seckillHandler := user.NewSeckillHandler(seckillService, orderService)
			authApiGroup.POST("/seckill/submit", seckillHandler.Submit)
			authApiGroup.GET("/seckill/result", seckillHandler.GetResult)
			authApiGroup.GET("/order/list", seckillHandler.OrderList)
			authApiGroup.GET("/order/:id", seckillHandler.OrderDetail)
			authApiGroup.POST("/order/pay", seckillHandler.PayOrder)
			authApiGroup.POST("/order/cancel", seckillHandler.CancelOrder)
		}
	}
}
