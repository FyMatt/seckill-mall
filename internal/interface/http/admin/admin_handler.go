package admin

import (
	"seckill-mall/internal/interface/dto"
	"seckill-mall/internal/service"
	"seckill-mall/pkg/util"
	"strconv"

	"github.com/gin-gonic/gin"
)

type AdminHandler struct {
	adminService *service.AdminService
}

func NewAdminHandler(adminService *service.AdminService) *AdminHandler {
	return &AdminHandler{adminService: adminService}
}

func (h *AdminHandler) Create(c *gin.Context) {
	var req dto.CreateAdminReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Fail(c, util.CodeParamError, util.GetErrorMsg(util.CodeParamError))
		return
	}

	err := h.adminService.CreateAdmin(c.Request.Context(), req.Username, req.Password, req.RealName, req.Phone, req.RoleIDs)
	if err != nil {
		util.Fail(c, util.CodeUserAlreadyExist, err.Error())
		return
	}

	util.Success(c, nil)
}

func (h *AdminHandler) Update(c *gin.Context) {
	var req dto.UpdateAdminReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Fail(c, util.CodeParamError, util.GetErrorMsg(util.CodeParamError))
		return
	}

	err := h.adminService.UpdateAdmin(c.Request.Context(), req.ID, req.RealName, req.Phone, req.Status, req.RoleIDs)
	if err != nil {
		util.Fail(c, util.CodeUserNotExist, err.Error())
		return
	}

	util.Success(c, nil)
}

func (h *AdminHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	list, total, err := h.adminService.GetAdminList(c.Request.Context(), page, pageSize)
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

func (h *AdminHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		util.Fail(c, util.CodeParamError, util.GetErrorMsg(util.CodeParamError))
		return
	}

	err = h.adminService.DeleteAdmin(c.Request.Context(), id)
	if err != nil {
		util.Fail(c, util.CodeSystemError, util.GetErrorMsg(util.CodeSystemError))
		return
	}

	util.Success(c, nil)
}
