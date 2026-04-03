package service

import (
	"context"
	"seckill-mall/internal/domain/model"
	"seckill-mall/internal/domain/repository"
)

type PermissionService struct {
	permissionRepo repository.PermissionRepository
}

func NewPermissionService(permissionRepo repository.PermissionRepository) *PermissionService {
	return &PermissionService{permissionRepo: permissionRepo}
}

func (s *PermissionService) CreatePermission(ctx context.Context, parentID int64, name, permissionKey string, typ int8, sort int, icon, path string) error {
	permission := &model.Permission{
		ParentID:      parentID,
		Name:          name,
		PermissionKey: permissionKey,
		Type:          typ,
		Sort:          sort,
		Icon:          icon,
		Path:          path,
	}
	return s.permissionRepo.Create(permission)
}

func (s *PermissionService) UpdatePermission(ctx context.Context, id int64, name, permissionKey string, sort int, icon, path string) error {
	permission, err := s.permissionRepo.GetByID(id)
	if err != nil {
		return err
	}
	permission.Name = name
	permission.PermissionKey = permissionKey
	permission.Sort = sort
	permission.Icon = icon
	permission.Path = path
	return s.permissionRepo.Update(permission)
}

func (s *PermissionService) GetPermissionTree(ctx context.Context) ([]*model.Permission, error) {
	return s.permissionRepo.GetTree()
}

func (s *PermissionService) DeletePermission(ctx context.Context, id int64) error {
	return s.permissionRepo.Delete(id)
}
