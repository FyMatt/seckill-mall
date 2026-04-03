package admin

import (
	"seckill-mall/internal/interface/dto"
	"seckill-mall/internal/service"
	"seckill-mall/pkg/util"
	"strconv"

	"github.com/gin-gonic/gin"
)

type SeckillHandler struct {
	activityService *service.SeckillActivityService
}

func NewSeckillHandler(activityService *service.SeckillActivityService) *SeckillHandler {
	return &SeckillHandler{activityService: activityService}
}

func (h *SeckillHandler) Create(c *gin.Context) {
	var req dto.CreateSeckillActivityReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Fail(c, util.CodeParamError, util.GetErrorMsg(util.CodeParamError))
		return
	}

	err := h.activityService.CreateActivity(c.Request.Context(), req.ProductID, req.Name, req.SeckillPrice, req.TotalStock, req.LimitCount, req.StartTime, req.EndTime)
	if err != nil {
		util.Fail(c, util.CodeSystemError, err.Error())
		return
	}

	util.Success(c, nil)
}

func (h *SeckillHandler) Update(c *gin.Context) {
	var req dto.UpdateSeckillActivityReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Fail(c, util.CodeParamError, util.GetErrorMsg(util.CodeParamError))
		return
	}

	err := h.activityService.UpdateActivity(c.Request.Context(), req.ID, req.Name, req.SeckillPrice, req.TotalStock, req.LimitCount, req.StartTime, req.EndTime)
	if err != nil {
		util.Fail(c, util.CodeSystemError, err.Error())
		return
	}

	util.Success(c, nil)
}

func (h *SeckillHandler) WarmUp(c *gin.Context) {
	var req dto.ActivityOperateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Fail(c, util.CodeParamError, util.GetErrorMsg(util.CodeParamError))
		return
	}

	err := h.activityService.WarmUpActivity(c.Request.Context(), req.ID)
	if err != nil {
		util.Fail(c, util.CodeSystemError, err.Error())
		return
	}

	util.SuccessWithMsg(c, "活动预热成功", nil)
}

func (h *SeckillHandler) Online(c *gin.Context) {
	var req dto.ActivityOperateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Fail(c, util.CodeParamError, util.GetErrorMsg(util.CodeParamError))
		return
	}

	err := h.activityService.OnlineActivity(c.Request.Context(), req.ID)
	if err != nil {
		util.Fail(c, util.CodeSystemError, err.Error())
		return
	}

	util.SuccessWithMsg(c, "活动上线成功", nil)
}

func (h *SeckillHandler) Offline(c *gin.Context) {
	var req dto.ActivityOperateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Fail(c, util.CodeParamError, util.GetErrorMsg(util.CodeParamError))
		return
	}

	err := h.activityService.OfflineActivity(c.Request.Context(), req.ID)
	if err != nil {
		util.Fail(c, util.CodeSystemError, err.Error())
		return
	}

	util.SuccessWithMsg(c, "活动下线成功", nil)
}

func (h *SeckillHandler) Detail(c *gin.Context) {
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

func (h *SeckillHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	status, _ := strconv.Atoi(c.DefaultQuery("status", "-1"))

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
