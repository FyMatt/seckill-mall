package service

import (
	"context"
	"encoding/json"
	"fmt"
	"seckill-mall/internal/domain/model"
	"seckill-mall/internal/domain/repository"
	"seckill-mall/internal/infrastructure/persistence"
	"time"

	"github.com/redis/go-redis/v9"
)

type UserAddressService struct {
	addressRepo repository.UserAddressRepository
	redisClient *redis.Client
}

func NewUserAddressService(addressRepo repository.UserAddressRepository) *UserAddressService {
	return &UserAddressService{
		addressRepo: addressRepo,
		redisClient: persistence.RedisClient,
	}
}

// 地址缓存Key前缀
const addressCacheKeyPrefix = "seckill:user:address:"

// getAddressCacheKey 生成地址缓存Key
func getAddressCacheKey(userID, addressID int64) string {
	return fmt.Sprintf("%s%d:%d", addressCacheKeyPrefix, userID, addressID)
}

func (s *UserAddressService) GetAddressList(ctx context.Context, userID int64) ([]*model.UserAddress, error) {
	return s.addressRepo.GetList(userID)
}

func (s *UserAddressService) CreateAddress(ctx context.Context, userID int64, receiver, phone, province, city, district, detailAddress string, isDefault int8) error {
	address := &model.UserAddress{
		UserID:        userID,
		Receiver:      receiver,
		Phone:         phone,
		Province:      province,
		City:          city,
		District:      district,
		DetailAddress: detailAddress,
		IsDefault:     isDefault,
	}
	err := s.addressRepo.Create(address)
	if err != nil {
		return err
	}

	// 创建成功后，同步缓存到Redis
	addressJson, _ := json.Marshal(address)
	s.redisClient.SetEx(ctx, getAddressCacheKey(userID, address.ID), addressJson, 24*time.Hour)
	return nil
}

func (s *UserAddressService) UpdateAddress(ctx context.Context, id, userID int64, receiver, phone, province, city, district, detailAddress string, isDefault int8) error {
	address, err := s.addressRepo.GetByID(id, userID)
	if err != nil {
		return err
	}

	address.Receiver = receiver
	address.Phone = phone
	address.Province = province
	address.City = city
	address.District = district
	address.DetailAddress = detailAddress
	address.IsDefault = isDefault

	err = s.addressRepo.Update(address)
	if err != nil {
		return err
	}

	// 更新成功后，同步更新Redis缓存
	addressJson, _ := json.Marshal(address)
	s.redisClient.SetEx(ctx, getAddressCacheKey(userID, id), addressJson, 24*time.Hour)
	return nil
}

func (s *UserAddressService) DeleteAddress(ctx context.Context, id, userID int64) error {
	err := s.addressRepo.Delete(id, userID)
	if err != nil {
		return err
	}

	// 删除成功后，同步删除Redis缓存
	s.redisClient.Del(ctx, getAddressCacheKey(userID, id))
	return nil
}

func (s *UserAddressService) CancelDefault(ctx context.Context, userID int64) error {
	return s.addressRepo.CancelDefault(userID)
}