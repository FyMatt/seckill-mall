package dto

type CreateProductReq struct {
	Name      string  `json:"name" binding:"required"`
	MainImage string  `json:"main_image" binding:"required"`
	SubImages string  `json:"sub_images"`
	Price     float64 `json:"price" binding:"required,gt=0"`
	Stock     int     `json:"stock" binding:"required,gte=0"`
	Detail    string  `json:"detail"`
}

type UpdateProductReq struct {
	ID        int64   `json:"id" binding:"required"`
	Name      string  `json:"name" binding:"required"`
	MainImage string  `json:"main_image" binding:"required"`
	SubImages string  `json:"sub_images"`
	Price     float64 `json:"price" binding:"required,gt=0"`
	Stock     int     `json:"stock" binding:"required,gte=0"`
	Detail    string  `json:"detail"`
}

type UpdateProductStatusReq struct {
	ID     int64 `json:"id" binding:"required"`
	Status int8  `json:"status" binding:"oneof=0 1"`
}
