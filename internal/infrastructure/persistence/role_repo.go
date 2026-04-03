package persistence

import (
	"seckill-mall/internal/domain/model"
	"seckill-mall/internal/domain/repository"

	"gorm.io/gorm"
)

type roleRepository struct {
	db *gorm.DB
}

func NewRoleRepository() repository.RoleRepository {
	return &roleRepository{db: DB}
}

func (r *roleRepository) GetByID(id int64) (*model.Role, error) {
	var role model.Role
	err := r.db.Where("id = ? AND is_deleted = 0", id).First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *roleRepository) Create(role *model.Role) error {
	return r.db.Create(role).Error
}

func (r *roleRepository) Update(role *model.Role) error {
	return r.db.Model(role).Updates(role).Error
}

func (r *roleRepository) List() ([]*model.Role, error) {
	var list []*model.Role
	err := r.db.Where("is_deleted = 0").Find(&list).Error
	return list, err
}

func (r *roleRepository) Delete(id int64) error {
	return r.db.Model(&model.Role{}).Where("id = ?", id).Update("is_deleted", 1).Error
}

func (r *roleRepository) GetAdminRoleList(adminID int64) ([]*model.Role, error) {
	var adminRoles []model.AdminRole
	err := r.db.Where("admin_id = ?", adminID).Find(&adminRoles).Error
	if err != nil {
		return nil, err
	}
	if len(adminRoles) == 0 {
		return []*model.Role{}, nil
	}
	roleIDs := make([]int64, len(adminRoles))
	for i, ar := range adminRoles {
		roleIDs[i] = ar.RoleID
	}
	var roles []*model.Role
	err = r.db.Where("id IN ? AND is_deleted = 0", roleIDs).Find(&roles).Error
	return roles, err
}

func (r *roleRepository) BindAdminRole(adminID int64, roleIDs []int64) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("admin_id = ?", adminID).Delete(&model.AdminRole{}).Error; err != nil {
			return err
		}
		if len(roleIDs) == 0 {
			return nil
		}
		var adminRoles []model.AdminRole
		for _, roleID := range roleIDs {
			adminRoles = append(adminRoles, model.AdminRole{
				AdminID: adminID,
				RoleID:  roleID,
			})
		}
		return tx.Create(&adminRoles).Error
	})
}

func (r *roleRepository) GetRolePermissionList(roleIDs []int64) ([]*model.Permission, error) {
	if len(roleIDs) == 0 {
		return []*model.Permission{}, nil
	}
	var rolePermissions []model.RolePermission
	err := r.db.Where("role_id IN ?", roleIDs).Find(&rolePermissions).Error
	if err != nil {
		return nil, err
	}
	if len(rolePermissions) == 0 {
		return []*model.Permission{}, nil
	}
	permissionIDs := make([]int64, len(rolePermissions))
	for i, rp := range rolePermissions {
		permissionIDs[i] = rp.PermissionID
	}
	var permissions []*model.Permission
	err = r.db.Where("id IN ? AND is_deleted = 0", permissionIDs).Find(&permissions).Error
	return permissions, err
}

func (r *roleRepository) BindRolePermission(roleID int64, permissionIDs []int64) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("role_id = ?", roleID).Delete(&model.RolePermission{}).Error; err != nil {
			return err
		}
		if len(permissionIDs) == 0 {
			return nil
		}
		var rolePermissions []model.RolePermission
		for _, pID := range permissionIDs {
			rolePermissions = append(rolePermissions, model.RolePermission{
				RoleID:       roleID,
				PermissionID: pID,
			})
		}
		return tx.Create(&rolePermissions).Error
	})
}
