package service

import (
	"context"
	"errors"
	"seckill-mall/internal/domain/repository"
	"seckill-mall/pkg/encrypt"
	"seckill-mall/pkg/jwt"
	"seckill-mall/pkg/util"
)

type AuthService struct {
	adminRepo repository.AdminRepository
	roleRepo  repository.RoleRepository
}

func NewAuthService(adminRepo repository.AdminRepository, roleRepo repository.RoleRepository) *AuthService {
	return &AuthService{
		adminRepo: adminRepo,
		roleRepo:  roleRepo,
	}
}

func (s *AuthService) AdminLogin(ctx context.Context, username, password string) (string, error) {
	admin, err := s.adminRepo.GetByUsername(username)
	if err != nil {
		return "", errors.New(util.GetErrorMsg(util.CodeUserNotExist))
	}

	if admin.Status == 1 {
		return "", errors.New(util.GetErrorMsg(util.CodeUserDisabled))
	}

	if !encrypt.CheckPassword(admin.Password, password) {
		return "", errors.New(util.GetErrorMsg(util.CodePasswordError))
	}

	token, err := jwt.GenerateToken(admin.ID, admin.Username, 1)
	if err != nil {
		return "", errors.New(util.GetErrorMsg(util.CodeSystemError))
	}

	return token, nil
}

func (s *AuthService) GetAdminPermission(ctx context.Context, adminID int64) ([]string, error) {
	roles, err := s.roleRepo.GetAdminRoleList(adminID)
	if err != nil {
		return nil, err
	}
	if len(roles) == 0 {
		return []string{}, nil
	}

	roleIDs := make([]int64, len(roles))
	for i, r := range roles {
		roleIDs[i] = r.ID
	}
	permissions, err := s.roleRepo.GetRolePermissionList(roleIDs)
	if err != nil {
		return nil, err
	}

	permissionKeys := make([]string, len(permissions))
	for i, p := range permissions {
		permissionKeys[i] = p.PermissionKey
	}

	return permissionKeys, nil
}
