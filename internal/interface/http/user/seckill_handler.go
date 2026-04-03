package user

import (
	"seckill-mall/internal/service"
	"seckill-mall/pkg/util"
	"strconv"

	"github.com/gin-gonic/gin"
)

type SeckillHandler struct {
	seckillService *service.SeckillService
	orderService   *service.OrderService
}

func NewSeckillHandler(seckillService *service.SeckillService, orderService *service.OrderService) *SeckillHandler {
	return &SeckillHandler{
		seckillService: seckillService,
		orderService:   orderService,
	}
}

func (h *SeckillHandler) Submit(c *gin.Context) {
	type SeckillSubmitReq struct {
		ActivityID int64 `json:"activity_id" binding:"required"`
		AddressID  int64 `json:"address_id" binding:"required"`
	}
	var req SeckillSubmitReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Fail(c, util.CodeParamError, util.GetErrorMsg(util.CodeParamError))
		return
	}

	userID, _ := c.Get("user_id")
	orderNo, err := h.seckillService.SubmitSeckill(c.Request.Context(), userID.(int64), req.ActivityID, req.AddressID)
	if err != nil {
		util.Fail(c, util.CodeSeckillFail, err.Error())
		return
	}

	util.Success(c, gin.H{
		"order_no": orderNo,
		"message":  "秒杀排队中，请稍后查询结果",
	})
}

func (h *SeckillHandler) GetResult(c *gin.Context) {
	orderNo := c.Query("order_no")
	if orderNo == "" {
		util.Fail(c, util.CodeParamError, util.GetErrorMsg(util.CodeParamError))
		return
	}

	userIDVal, _ := c.Get("user_id")
	userID, ok := userIDVal.(int64)
	if !ok {
		util.Fail(c, util.CodeUserNotExist, "用户未登录")
		return
	}

	status, err := h.seckillService.GetSeckillResult(c.Request.Context(), orderNo, userID)
	if err != nil {
		util.Fail(c, util.CodeOrderNotExist, err.Error())
		return
	}

	util.Success(c, gin.H{
		"order_no": orderNo,
		"status":   status,
	})
}


func (h *SeckillHandler) OrderList(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	status, _ := strconv.Atoi(c.DefaultQuery("status", "-1"))

	userID, _ := c.Get("user_id")
	list, total, err := h.orderService.GetOrderList(c.Request.Context(), userID.(int64), int8(status), page, pageSize)
	if err != nil {
		util.Fail(c, util.CodeSystemError, util.GetErrorMsg(util.CodeSystemError))
		return
	}

	util.Success(c, gin.H{
		"list":  list,
		"total": total,
		"page":  page,
	})
}

func (h *SeckillHandler) OrderDetail(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		util.Fail(c, util.CodeParamError, util.GetErrorMsg(util.CodeParamError))
		return
	}

	userID, _ := c.Get("user_id")
	order, err := h.orderService.GetOrderDetail(c.Request.Context(), id, userID.(int64))
	if err != nil {
		util.Fail(c, util.CodeOrderNotExist, err.Error())
		return
	}

	util.Success(c, order)
}

func (h *SeckillHandler) PayOrder(c *gin.Context) {
	type PayOrderReq struct {
		OrderNo string `json:"order_no" binding:"required"`
	}
	var req PayOrderReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Fail(c, util.CodeParamError, util.GetErrorMsg(util.CodeParamError))
		return
	}

	userID, _ := c.Get("user_id")
	err := h.orderService.PayOrder(c.Request.Context(), req.OrderNo, userID.(int64))
	if err != nil {
		util.Fail(c, util.CodeOrderStatusError, err.Error())
		return
	}

	util.SuccessWithMsg(c, "支付成功", nil)
}

func (h *SeckillHandler) CancelOrder(c *gin.Context) {
	type CancelOrderReq struct {
		OrderNo string `json:"order_no" binding:"required"`
	}
	var req CancelOrderReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Fail(c, util.CodeParamError, util.GetErrorMsg(util.CodeParamError))
		return
	}

	userID, _ := c.Get("user_id")
	err := h.orderService.CancelOrder(c.Request.Context(), req.OrderNo, userID.(int64))
	if err != nil {
		util.Fail(c, util.CodeOrderStatusError, err.Error())
		return
	}

	util.SuccessWithMsg(c, "订单已取消", nil)
}
