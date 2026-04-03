package service

import (
	"context"
	"errors"
	"seckill-mall/internal/domain/model"
	"seckill-mall/internal/domain/repository"
	"seckill-mall/pkg/encrypt"
	"seckill-mall/pkg/util"
)

type AdminService struct {
	adminRepo repository.AdminRepository
	roleRepo  repository.RoleRepository
}

func NewAdminService(adminRepo repository.AdminRepository, roleRepo repository.RoleRepository) *AdminService {
	return &AdminService{
		adminRepo: adminRepo,
		roleRepo:  roleRepo,
	}
}

func (s *AdminService) CreateAdmin(ctx context.Context, username, password, realName, phone string, roleIDs []int64) error {
	existAdmin, _ := s.adminRepo.GetByUsername(username)
	if existAdmin != nil {
		return errors.New(util.GetErrorMsg(util.CodeUserAlreadyExist))
	}

	hashedPwd, err := encrypt.EncryptPassword(password)
	if err != nil {
		return errors.New(util.GetErrorMsg(util.CodeSystemError))
	}

	admin := &model.Admin{
		Username: username,
		Password: hashedPwd,
		RealName: realName,
		Phone:    phone,
		Status:   0,
	}
	err = s.adminRepo.Create(admin)
	if err != nil {
		return err
	}

	return s.roleRepo.BindAdminRole(admin.ID, roleIDs)
}

func (s *AdminService) UpdateAdmin(ctx context.Context, id int64, realName, phone string, status int8, roleIDs []int64) error {
	admin, err := s.adminRepo.GetByID(id)
	if err != nil {
		return errors.New(util.GetErrorMsg(util.CodeUserNotExist))
	}

	admin.RealName = realName
	admin.Phone = phone
	admin.Status = status

	err = s.adminRepo.Update(admin)
	if err != nil {
		return err
	}

	return s.roleRepo.BindAdminRole(id, roleIDs)
}

func (s *AdminService) GetAdminList(ctx context.Context, page, pageSize int) ([]*model.Admin, int64, error) {
	return s.adminRepo.List(page, pageSize)
}

func (s *AdminService) DeleteAdmin(ctx context.Context, id int64) error {
	return s.adminRepo.Delete(id)
}
