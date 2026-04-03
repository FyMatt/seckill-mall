package admin

import (
	"seckill-mall/internal/interface/dto"
	"seckill-mall/internal/service"
	"seckill-mall/pkg/util"
	"strconv"

	"github.com/gin-gonic/gin"
)

type RoleHandler struct {
	roleService *service.RoleService
}

func NewRoleHandler(roleService *service.RoleService) *RoleHandler {
	return &RoleHandler{roleService: roleService}
}

func (h *RoleHandler) Create(c *gin.Context) {
	var req dto.CreateRoleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Fail(c, util.CodeParamError, util.GetErrorMsg(util.CodeParamError))
		return
	}

	err := h.roleService.CreateRole(c.Request.Context(), req.Name, req.Description)
	if err != nil {
		util.Fail(c, util.CodeSystemError, util.GetErrorMsg(util.CodeSystemError))
		return
	}

	util.Success(c, nil)
}

func (h *RoleHandler) Update(c *gin.Context) {
	var req dto.UpdateRoleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Fail(c, util.CodeParamError, util.GetErrorMsg(util.CodeParamError))
		return
	}

	err := h.roleService.UpdateRole(c.Request.Context(), req.ID, req.Name, req.Description)
	if err != nil {
		util.Fail(c, util.CodeSystemError, util.GetErrorMsg(util.CodeSystemError))
		return
	}

	util.Success(c, nil)
}

func (h *RoleHandler) List(c *gin.Context) {
	list, err := h.roleService.GetRoleList(c.Request.Context())
	if err != nil {
		util.Fail(c, util.CodeSystemError, util.GetErrorMsg(util.CodeSystemError))
		return
	}

	util.Success(c, list)
}

func (h *RoleHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		util.Fail(c, util.CodeParamError, util.GetErrorMsg(util.CodeParamError))
		return
	}

	err = h.roleService.DeleteRole(c.Request.Context(), id)
	if err != nil {
		util.Fail(c, util.CodeSystemError, util.GetErrorMsg(util.CodeSystemError))
		return
	}

	util.Success(c, nil)
}

func (h *RoleHandler) BindPermission(c *gin.Context) {
	var req dto.BindRolePermissionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Fail(c, util.CodeParamError, util.GetErrorMsg(util.CodeParamError))
		return
	}

	err := h.roleService.BindRolePermission(c.Request.Context(), req.RoleID, req.PermissionIDs)
	if err != nil {
		util.Fail(c, util.CodeSystemError, util.GetErrorMsg(util.CodeSystemError))
		return
	}

	util.Success(c, nil)
}

func (h *RoleHandler) GetPermission(c *gin.Context) {
	roleID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		util.Fail(c, util.CodeParamError, util.GetErrorMsg(util.CodeParamError))
		return
	}

	permissions, err := h.roleService.GetRolePermission(c.Request.Context(), roleID)
	if err != nil {
		util.Fail(c, util.CodeSystemError, util.GetErrorMsg(util.CodeSystemError))
		return
	}

	util.Success(c, permissions)
}
