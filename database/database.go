package database

import (
	"fmt"
	"os"
	"strings"
	"yzyshop/models"

	"github.com/gofiber/fiber/v2/log"
	"github.com/joho/godotenv"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type Database struct {
	db *gorm.DB
}

func NewDatabase() (*Database, error) {
	if err := godotenv.Load(".env"); err == nil {
		log.Info("Loaded environment from .env")
	}
	connStr := os.Getenv("CONN_STR")
	if strings.TrimSpace(connStr) == "" {
		return nil, fmt.Errorf("CONN_STR is empty. Ensure .env is loaded and contains CONN_STR")
	}

	db, err := gorm.Open(sqlite.Open(connStr), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		log.Fatalf("Failed to connect to database %v\n, dsn: %s", err, connStr)
	}

	err = db.AutoMigrate(&models.Product{})

	if err != nil {
		log.Fatalf("Failed to auto migration %v", err)
	}
	return &Database{db: db}, nil
}

func (d *Database) GetConnection() *gorm.DB {
	return d.db
}
