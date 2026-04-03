package persistence

import (
	"seckill-mall/internal/domain/model"
	"seckill-mall/internal/domain/repository"

	"gorm.io/gorm"
)

type permissionRepository struct {
	db *gorm.DB
}

func NewPermissionRepository() repository.PermissionRepository {
	return &permissionRepository{db: DB}
}

func (r *permissionRepository) GetByID(id int64) (*model.Permission, error) {
	var permission model.Permission
	err := r.db.Where("id = ? AND is_deleted = 0", id).First(&permission).Error
	if err != nil {
		return nil, err
	}
	return &permission, nil
}

func (r *permissionRepository) Create(permission *model.Permission) error {
	return r.db.Create(permission).Error
}

func (r *permissionRepository) Update(permission *model.Permission) error {
	return r.db.Model(permission).Updates(permission).Error
}

func (r *permissionRepository) List() ([]*model.Permission, error) {
	var list []*model.Permission
	err := r.db.Where("is_deleted = 0").Order("sort ASC").Find(&list).Error
	return list, err
}

func (r *permissionRepository) Delete(id int64) error {
	return r.db.Model(&model.Permission{}).Where("id = ?", id).Update("is_deleted", 1).Error
}

func (r *permissionRepository) GetTree() ([]*model.Permission, error) {
	allPermissions, err := r.List()
	if err != nil {
		return nil, err
	}
	permissionMap := make(map[int64][]*model.Permission)
	for _, p := range allPermissions {
		permissionMap[p.ParentID] = append(permissionMap[p.ParentID], p)
	}
	rootPermissions := permissionMap[0]
	for _, root := range rootPermissions {
		fillChildren(root, permissionMap)
	}
	return rootPermissions, nil
}

func fillChildren(parent *model.Permission, permissionMap map[int64][]*model.Permission) {
	children := permissionMap[parent.ID]
	if len(children) == 0 {
		return
	}
	for _, child := range children {
		fillChildren(child, permissionMap)
	}
}
