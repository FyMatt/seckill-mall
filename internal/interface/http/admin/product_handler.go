package admin

import (
	"seckill-mall/internal/interface/dto"
	"seckill-mall/internal/service"
	"seckill-mall/pkg/util"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	productService *service.ProductService
}

func NewProductHandler(productService *service.ProductService) *ProductHandler {
	return &ProductHandler{productService: productService}
}

func (h *ProductHandler) Create(c *gin.Context) {
	var req dto.CreateProductReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Fail(c, util.CodeParamError, util.GetErrorMsg(util.CodeParamError))
		return
	}

	err := h.productService.CreateProduct(c.Request.Context(), req.Name, req.MainImage, req.SubImages, req.Price, req.Stock, req.Detail)
	if err != nil {
		util.Fail(c, util.CodeSystemError, util.GetErrorMsg(util.CodeSystemError))
		return
	}

	util.Success(c, nil)
}

func (h *ProductHandler) Update(c *gin.Context) {
	var req dto.UpdateProductReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Fail(c, util.CodeParamError, util.GetErrorMsg(util.CodeParamError))
		return
	}

	err := h.productService.UpdateProduct(c.Request.Context(), req.ID, req.Name, req.MainImage, req.SubImages, req.Price, req.Stock, req.Detail)
	if err != nil {
		util.Fail(c, util.CodeProductNotExist, err.Error())
		return
	}

	util.Success(c, nil)
}

func (h *ProductHandler) Detail(c *gin.Context) {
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

	util.Success(c, product)
}

func (h *ProductHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	status, _ := strconv.Atoi(c.DefaultQuery("status", "-1"))

	list, total, err := h.productService.GetProductList(c.Request.Context(), page, pageSize, int8(status))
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

func (h *ProductHandler) UpdateStatus(c *gin.Context) {
	var req dto.UpdateProductStatusReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Fail(c, util.CodeParamError, util.GetErrorMsg(util.CodeParamError))
		return
	}

	err := h.productService.UpdateProductStatus(c.Request.Context(), req.ID, req.Status)
	if err != nil {
		util.Fail(c, util.CodeProductNotExist, err.Error())
		return
	}

	util.Success(c, nil)
}
