package main

import (
	"yzyshop/cmd/routes"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/log"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(".env"); err == nil {
		log.Info("Loaded environment from .env")
	} else {
		log.Info(".env not found; relying on process environment")
	}

	app := fiber.New(fiber.Config{
		Prefork: false,
	})

	routes.SetupRoutes(app)

	app.Use(logger.New())
	app.Use(compress.New())
	app.Use(limiter.New())

	log.Fatal(app.Listen(":3333"))
}
