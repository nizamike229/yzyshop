package repository

import (
	"yzyshop/models"

	"github.com/gofiber/fiber/v2/log"
	"gorm.io/gorm"
)

type ProductRepository interface {
	CreateProduct(request models.ProductRequest) (string, error)
	GetProducts() ([]models.Product, error)
	GetById(id int) (models.Product, error)
	DeleteProduct(id int) error
}

type productRepository struct {
	db *gorm.DB
}

func (p productRepository) CreateProduct(request models.ProductRequest) (string, error) {
	product := models.Product{
		Model:       gorm.Model{},
		Name:        request.Name,
		Price:       request.Price,
		Description: request.Description,
	}
	err := p.db.Table("products").Create(&product)
	if err != nil {
		log.Error("Failed to create event")
		return "", err.Error
	}
	return "success", nil
}

func (p productRepository) GetProducts() ([]models.Product, error) {
	var products []models.Product
	result := p.db.Find(&products)
	if result.Error != nil {
		log.Error("Failed to get products")
		return nil, result.Error
	}
	return products, nil
}

func (p productRepository) GetById(id int) (models.Product, error) {
	var product models.Product
	result := p.db.First(&product, id)
	if result.Error != nil {
		log.Error("Failed to get product")
		return product, result.Error
	}
	return product, nil
}
func (p productRepository) DeleteProduct(id int) error {
	var product models.Product
	result := p.db.Delete(&product, id)
	if result.Error != nil {
		log.Error("Failed to delete product")
		return result.Error
	}
	return nil
}

func NewProductRepository(db *gorm.DB) *productRepository {
	return &productRepository{db: db}
}
