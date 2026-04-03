package service

import (
	"context"
	"errors"
	"seckill-mall/internal/domain/model"
	"seckill-mall/internal/domain/repository"
	"seckill-mall/pkg/util"
)

type ProductService struct {
	productRepo repository.ProductRepository
}

func NewProductService(productRepo repository.ProductRepository) *ProductService {
	return &ProductService{productRepo: productRepo}
}

func (s *ProductService) CreateProduct(ctx context.Context, name, mainImage, subImages string, price float64, stock int, detail string) error {
	product := &model.Product{
		Name:      name,
		MainImage: mainImage,
		SubImages: subImages,
		Price:     price,
		Stock:     stock,
		Detail:    detail,
		Status:    0,
	}
	return s.productRepo.Create(product)
}

func (s *ProductService) UpdateProduct(ctx context.Context, id int64, name, mainImage, subImages string, price float64, stock int, detail string) error {
	product, err := s.productRepo.GetByID(id)
	if err != nil {
		return errors.New(util.GetErrorMsg(util.CodeProductNotExist))
	}

	product.Name = name
	product.MainImage = mainImage
	product.SubImages = subImages
	product.Price = price
	product.Stock = stock
	product.Detail = detail

	return s.productRepo.Update(product)
}

func (s *ProductService) GetProductDetail(ctx context.Context, id int64) (*model.Product, error) {
	product, err := s.productRepo.GetByID(id)
	if err != nil {
		return nil, errors.New(util.GetErrorMsg(util.CodeProductNotExist))
	}
	return product, nil
}

func (s *ProductService) GetProductList(ctx context.Context, page, pageSize int, status int8) ([]*model.Product, int64, error) {
	return s.productRepo.List(page, pageSize, status)
}

func (s *ProductService) UpdateProductStatus(ctx context.Context, id int64, status int8) error {
	_, err := s.productRepo.GetByID(id)
	if err != nil {
		return errors.New(util.GetErrorMsg(util.CodeProductNotExist))
	}
	return s.productRepo.UpdateStatus(id, status)
}
