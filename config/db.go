package config

import (
	"log"
	"os"

	"example.com/events-app/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	dsn := os.Getenv("DATABASE_URI")
	if dsn == "" {
		log.Fatal("DATABASE_URI environment variable is not set")
	}

	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		log.Fatal("gagal terkoneksi di database", err)
	}

	err = database.AutoMigrate(&models.Event{}, &models.User{})
	if err != nil {
		log.Fatal("gagal melakukan migration database :", err)
	}

	DB = database
	log.Println("berhasil terkoneksi ke database")
}
