package dto

type UserRegisterReq struct {
	Phone    string `json:"phone" binding:"required,len=11"`
	Password string `json:"password" binding:"required,min=6"`
	Nickname string `json:"nickname"`
}

type UserLoginReq struct {
	Phone    string `json:"phone" binding:"required,len=11"`
	Password string `json:"password" binding:"required"`
}

type CreateAddressReq struct {
	Receiver      string `json:"receiver" binding:"required"`
	Phone         string `json:"phone" binding:"required,len=11"`
	Province      string `json:"province" binding:"required"`
	City          string `json:"city" binding:"required"`
	District      string `json:"district" binding:"required"`
	DetailAddress string `json:"detail_address" binding:"required"`
	IsDefault     int8   `json:"is_default" binding:"oneof=0 1"`
}

type UpdateAddressReq struct {
	ID            int64  `json:"id" binding:"required"`
	Receiver      string `json:"receiver" binding:"required"`
	Phone         string `json:"phone" binding:"required,len=11"`
	Province      string `json:"province" binding:"required"`
	City          string `json:"city" binding:"required"`
	District      string `json:"district" binding:"required"`
	DetailAddress string `json:"detail_address" binding:"required"`
	IsDefault     int8   `json:"is_default" binding:"oneof=0 1"`
}
