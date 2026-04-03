package service

import (
	"context"
	"errors"
	"seckill-mall/internal/domain/model"
	"seckill-mall/internal/domain/repository"
	"seckill-mall/pkg/encrypt"
	"seckill-mall/pkg/jwt"
	"seckill-mall/pkg/util"
)

type UserService struct {
	userRepo repository.UserRepository
}

func NewUserService(userRepo repository.UserRepository) *UserService {
	return &UserService{userRepo: userRepo}
}

func (s *UserService) Register(ctx context.Context, phone, password, nickname string) error {
	existUser, _ := s.userRepo.GetByPhone(phone)
	if existUser != nil {
		return errors.New(util.GetErrorMsg(util.CodeUserAlreadyExist))
	}

	hashedPwd, err := encrypt.EncryptPassword(password)
	if err != nil {
		return errors.New(util.GetErrorMsg(util.CodeSystemError))
	}

	user := &model.User{
		Phone:    phone,
		Password: hashedPwd,
		Nickname: nickname,
		Status:   0,
	}
	return s.userRepo.Create(user)
}

func (s *UserService) Login(ctx context.Context, phone, password string) (string, error) {
	user, err := s.userRepo.GetByPhone(phone)
	if err != nil {
		return "", errors.New(util.GetErrorMsg(util.CodeUserNotExist))
	}

	if user.Status == 1 {
		return "", errors.New(util.GetErrorMsg(util.CodeUserDisabled))
	}

	if !encrypt.CheckPassword(user.Password, password) {
		return "", errors.New(util.GetErrorMsg(util.CodePasswordError))
	}

	token, err := jwt.GenerateToken(user.ID, user.Nickname, 0)
	if err != nil {
		return "", errors.New(util.GetErrorMsg(util.CodeSystemError))
	}

	return token, nil
}

func (s *UserService) GetUserInfo(ctx context.Context, userID int64) (*model.User, error) {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, errors.New(util.GetErrorMsg(util.CodeUserNotExist))
	}
	return user, nil
}
