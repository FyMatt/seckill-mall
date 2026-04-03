package admin

import (
	"seckill-mall/internal/interface/dto"
	"seckill-mall/internal/service"
	"seckill-mall/pkg/util"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.AdminLoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Fail(c, util.CodeParamError, util.GetErrorMsg(util.CodeParamError))
		return
	}

	token, err := h.authService.AdminLogin(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		util.Fail(c, util.CodePasswordError, err.Error())
		return
	}

	util.Success(c, gin.H{"token": token})
}

func (h *AuthHandler) GetPermission(c *gin.Context) {
	adminID, _ := c.Get("user_id")
	permissions, err := h.authService.GetAdminPermission(c.Request.Context(), adminID.(int64))
	if err != nil {
		util.Fail(c, util.CodeSystemError, util.GetErrorMsg(util.CodeSystemError))
		return
	}

	util.Success(c, gin.H{"permissions": permissions})
}
