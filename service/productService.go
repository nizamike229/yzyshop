package service

import (
	"yzyshop/models"
	"yzyshop/repository"

	"github.com/gofiber/fiber/v2/log"
)

type ProductService interface {
	CreateProduct(request models.ProductRequest) (string, error)
	GetProducts() ([]models.Product, error)
	GetById(id int) (models.Product, error)
	DeleteProduct(id int) error
}

type productService struct {
	productRepo *repository.ProductRepository
}

func (p productService) CreateProduct(request models.ProductRequest) (string, error) {
	result, err := (*p.productRepo).CreateProduct(request)
	if err != nil {
		log.Error(err)
		return result, err
	}
	return result, nil
}

func (p productService) GetProducts() ([]models.Product, error) {
	result, err := (*p.productRepo).GetProducts()
	if err != nil {
		log.Error(err)
		return result, err
	}
	return result, nil
}

func (p productService) GetById(id int) (models.Product, error) {
	result, err := (*p.productRepo).GetById(id)
	if err != nil {
		log.Error(err)
		return result, err
	}
	return result, nil
}

func (p productService) DeleteProduct(id int) error {
	err := (*p.productRepo).DeleteProduct(id)
	if err != nil {
		log.Error(err)
		return err
	}
	return nil
}

func NewProductService(productRepo *repository.ProductRepository) *productService {
	return &productService{productRepo: productRepo}
}
