package service

import (
	"context"
	"seckill-mall/internal/domain/model"
	"seckill-mall/internal/domain/repository"
)

type RoleService struct {
	roleRepo repository.RoleRepository
}

func NewRoleService(roleRepo repository.RoleRepository) *RoleService {
	return &RoleService{roleRepo: roleRepo}
}

func (s *RoleService) CreateRole(ctx context.Context, name, description string) error {
	role := &model.Role{
		Name:        name,
		Description: description,
	}
	return s.roleRepo.Create(role)
}

func (s *RoleService) UpdateRole(ctx context.Context, id int64, name, description string) error {
	role, err := s.roleRepo.GetByID(id)
	if err != nil {
		return err
	}
	role.Name = name
	role.Description = description
	return s.roleRepo.Update(role)
}

func (s *RoleService) GetRoleList(ctx context.Context) ([]*model.Role, error) {
	return s.roleRepo.List()
}

func (s *RoleService) DeleteRole(ctx context.Context, id int64) error {
	return s.roleRepo.Delete(id)
}

func (s *RoleService) BindRolePermission(ctx context.Context, roleID int64, permissionIDs []int64) error {
	return s.roleRepo.BindRolePermission(roleID, permissionIDs)
}

func (s *RoleService) GetRolePermission(ctx context.Context, roleID int64) ([]*model.Permission, error) {
	return s.roleRepo.GetRolePermissionList([]int64{roleID})
}
