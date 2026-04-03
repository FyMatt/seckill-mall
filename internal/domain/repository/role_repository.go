package repository

import (
	"seckill-mall/internal/domain/model"
)

type RoleRepository interface {
	GetByID(id int64) (*model.Role, error)
	Create(role *model.Role) error
	Update(role *model.Role) error
	List() ([]*model.Role, error)
	Delete(id int64) error
	GetAdminRoleList(adminID int64) ([]*model.Role, error)
	BindAdminRole(adminID int64, roleIDs []int64) error
	GetRolePermissionList(roleIDs []int64) ([]*model.Permission, error)
	BindRolePermission(roleID int64, permissionIDs []int64) error
}
