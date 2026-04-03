package user

import (
	"seckill-mall/internal/service"
	"seckill-mall/pkg/util"
	"strconv"

	"github.com/gin-gonic/gin"
)

type MallHandler struct {
	productService  *service.ProductService
	activityService *service.SeckillActivityService
}

func NewMallHandler(productService *service.ProductService, activityService *service.SeckillActivityService) *MallHandler {
	return &MallHandler{
		productService:  productService,
		activityService: activityService,
	}
}

func (h *MallHandler) ProductList(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	list, total, err := h.productService.GetProductList(c.Request.Context(), page, pageSize, 1)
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

func (h *MallHandler) ProductDetail(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		util.Fail(c, util.CodeParamError, util.GetErrorMsg(util.CodeParamError))
		return
	}

	product, err := h.productService.GetProductDetail(c.Request.Context(), id)
	if err != nil {
		util.Fail(c, util.CodeProductNotExist, err.Error())
		return
	}
	if product.Status == 0 {
		util.Fail(c, util.CodeProductOffline, util.GetErrorMsg(util.CodeProductOffline))
		return
	}

	util.Success(c, product)
}

func (h *MallHandler) ActivityList(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	status, _ := strconv.Atoi(c.DefaultQuery("status", "1"))

	list, total, err := h.activityService.GetActivityList(c.Request.Context(), page, pageSize, int8(status))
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

func (h *MallHandler) ActivityDetail(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		util.Fail(c, util.CodeParamError, util.GetErrorMsg(util.CodeParamError))
		return
	}

	activity, err := h.activityService.GetActivityDetail(c.Request.Context(), id)
	if err != nil {
		util.Fail(c, util.CodeActivityNotExist, err.Error())
		return
	}

	util.Success(c, activity)
}
