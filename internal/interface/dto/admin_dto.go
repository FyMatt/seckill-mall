package dto

type AdminLoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type CreateAdminReq struct {
	Username string  `json:"username" binding:"required"`
	Password string  `json:"password" binding:"required,min=6"`
	RealName string  `json:"real_name"`
	Phone    string  `json:"phone"`
	RoleIDs  []int64 `json:"role_ids"`
}

type UpdateAdminReq struct {
	ID       int64   `json:"id" binding:"required"`
	RealName string  `json:"real_name"`
	Phone    string  `json:"phone"`
	Status   int8    `json:"status" binding:"oneof=0 1"`
	RoleIDs  []int64 `json:"role_ids"`
}

type CreateRoleReq struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

type UpdateRoleReq struct {
	ID          int64  `json:"id" binding:"required"`
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

type BindRolePermissionReq struct {
	RoleID        int64   `json:"role_id" binding:"required"`
	PermissionIDs []int64 `json:"permission_ids"`
}

type CreatePermissionReq struct {
	ParentID      int64  `json:"parent_id"`
	Name          string `json:"name" binding:"required"`
	PermissionKey string `json:"permission_key" binding:"required"`
	Type          int8   `json:"type" binding:"oneof=1 2"`
	Sort          int    `json:"sort"`
	Icon          string `json:"icon"`
	Path          string `json:"path"`
}

type UpdatePermissionReq struct {
	ID            int64  `json:"id" binding:"required"`
	Name          string `json:"name" binding:"required"`
	PermissionKey string `json:"permission_key" binding:"required"`
	Sort          int    `json:"sort"`
	Icon          string `json:"icon"`
	Path          string `json:"path"`
}
