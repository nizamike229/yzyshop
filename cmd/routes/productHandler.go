package routes

import (
	"log"
	"strconv"
	database2 "yzyshop/database"
	"yzyshop/models"
	"yzyshop/repository"
	"yzyshop/service"

	"github.com/gofiber/fiber/v2"
)

var productService = service.NewProductService(getRepo())

func GetProducts(ctx *fiber.Ctx) error {
	result, err := productService.GetProducts()
	if err != nil {
		return ctx.Status(500).JSON(models.ResponseModel{
			StatusCode: 500,
			Message:    err.Error(),
			Error:      true,
			Data:       nil,
		})
	}
	return ctx.Status(200).JSON(models.ResponseModel{
		StatusCode: 200,
		Message:    "OK",
		Error:      false,
		Data:       result,
	})
}
func GetProductById(ctx *fiber.Ctx) error {
	requestId := ctx.Query("id")
	id, err := strconv.Atoi(requestId)
	if err != nil {
		return ctx.Status(400).JSON(models.ResponseModel{
			StatusCode: 400,
			Message:    "Failed to parse request body",
			Error:      true,
			Data:       nil,
		})
	}
	result, err := productService.GetById(id)
	if err != nil {
		return ctx.Status(500).JSON(models.ResponseModel{
			StatusCode: 500,
			Message:    err.Error(),
			Error:      true,
			Data:       nil,
		})
	}
	return ctx.Status(200).JSON(models.ResponseModel{
		StatusCode: 200,
		Message:    "OK",
		Error:      false,
		Data:       result,
	})
}
func CreateProduct(ctx *fiber.Ctx) error {
	product := new(models.ProductRequest)
	if err := ctx.BodyParser(product); err != nil {
		return ctx.Status(400).JSON(models.ResponseModel{
			StatusCode: 400,
			Message:    "Failed to parse request body",
			Error:      true,
			Data:       nil,
		})
	}
	result, err := productService.CreateProduct(*product)
	if err != nil {
		return ctx.Status(500).JSON(models.ResponseModel{
			StatusCode: 500,
			Message:    err.Error(),
			Error:      true,
		})
	}
	return ctx.Status(201).JSON(models.ResponseModel{
		StatusCode: 201,
		Message:    result,
	})
}

func getDb() *database2.Database {
	db, err := database2.NewDatabase()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	return db
}

func getRepo() *repository.ProductRepository {
	db := getDb()
	productRepo := repository.NewProductRepository(db.GetConnection())
	var repo repository.ProductRepository = productRepo
	return &repo
}
