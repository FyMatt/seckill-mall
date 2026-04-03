package user

import (
	"seckill-mall/internal/interface/dto"
	"seckill-mall/internal/service"
	"seckill-mall/pkg/util"
	"strconv"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService    *service.UserService
	addressService *service.UserAddressService
}

func NewUserHandler(userService *service.UserService, addressService *service.UserAddressService) *UserHandler {
	return &UserHandler{
		userService:    userService,
		addressService: addressService,
	}
}

func (h *UserHandler) Register(c *gin.Context) {
	var req dto.UserRegisterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Fail(c, util.CodeParamError, util.GetErrorMsg(util.CodeParamError))
		return
	}

	err := h.userService.Register(c.Request.Context(), req.Phone, req.Password, req.Nickname)
	if err != nil {
		util.Fail(c, util.CodeUserAlreadyExist, err.Error())
		return
	}

	util.SuccessWithMsg(c, "注册成功", nil)
}

func (h *UserHandler) Login(c *gin.Context) {
	var req dto.UserLoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Fail(c, util.CodeParamError, util.GetErrorMsg(util.CodeParamError))
		return
	}

	token, err := h.userService.Login(c.Request.Context(), req.Phone, req.Password)
	if err != nil {
		util.Fail(c, util.CodePasswordError, err.Error())
		return
	}

	util.Success(c, gin.H{"token": token})
}

func (h *UserHandler) GetUserInfo(c *gin.Context) {
	userID, _ := c.Get("user_id")
	user, err := h.userService.GetUserInfo(c.Request.Context(), userID.(int64))
	if err != nil {
		util.Fail(c, util.CodeUserNotExist, err.Error())
		return
	}

	util.Success(c, user)
}

func (h *UserHandler) GetAddressList(c *gin.Context) {
	userID, _ := c.Get("user_id")
	list, err := h.addressService.GetAddressList(c.Request.Context(), userID.(int64))
	if err != nil {
		util.Fail(c, util.CodeSystemError, util.GetErrorMsg(util.CodeSystemError))
		return
	}

	util.Success(c, list)
}

func (h *UserHandler) CreateAddress(c *gin.Context) {
	var req dto.CreateAddressReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Fail(c, util.CodeParamError, util.GetErrorMsg(util.CodeParamError))
		return
	}

	userID, _ := c.Get("user_id")
	err := h.addressService.CreateAddress(c.Request.Context(), userID.(int64), req.Receiver, req.Phone, req.Province, req.City, req.District, req.DetailAddress, req.IsDefault)
	if err != nil {
		util.Fail(c, util.CodeSystemError, util.GetErrorMsg(util.CodeSystemError))
		return
	}

	util.SuccessWithMsg(c, "创建成功", nil)
}

func (h *UserHandler) UpdateAddress(c *gin.Context) {
	var req dto.UpdateAddressReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Fail(c, util.CodeParamError, util.GetErrorMsg(util.CodeParamError))
		return
	}

	userID, _ := c.Get("user_id")
	err := h.addressService.UpdateAddress(c.Request.Context(), req.ID, userID.(int64), req.Receiver, req.Phone, req.Province, req.City, req.District, req.DetailAddress, req.IsDefault)
	if err != nil {
		util.Fail(c, util.CodeSystemError, util.GetErrorMsg(util.CodeSystemError))
		return
	}

	util.SuccessWithMsg(c, "更新成功", nil)
}

func (h *UserHandler) DeleteAddress(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		util.Fail(c, util.CodeParamError, util.GetErrorMsg(util.CodeParamError))
		return
	}

	userID, _ := c.Get("user_id")
	err = h.addressService.DeleteAddress(c.Request.Context(), id, userID.(int64))
	if err != nil {
		util.Fail(c, util.CodeSystemError, util.GetErrorMsg(util.CodeSystemError))
		return
	}

	util.SuccessWithMsg(c, "删除成功", nil)
}
