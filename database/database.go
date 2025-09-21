package database

import (
	"fmt"
	"log"

	"github.com/nyier/RESTfulAPI/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	var err error
	dsn := "host=localhost user=postgres password=123 dbname=bookstore port=5432"
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Could not connect to database: %v", err)
	}
	fmt.Println("Connected to database")

	DB.AutoMigrate(&models.Book{})

	if err := SeedBooks(DB); err != nil {
		log.Fatal("Failed to seed books:", err)
	}
}
