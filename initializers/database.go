package initializers

import (
	"fmt"
	"log"
	"os"

	"github.com/scientist-v08/bphs/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB
var GeoapifyAPIKey string

func ConnectToDb() {
	var err error

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_SSLMODE"),
	)
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database")
	}

	GeoapifyAPIKey = os.Getenv("GEOAPIFY_API_KEY")
	if GeoapifyAPIKey == "" {
		log.Fatal("GEOAPIFY_API_KEY is not configured")
	}

	err = DB.AutoMigrate(
		&models.User{}, &models.Session{},
	)
	if err != nil {
		log.Fatal("Failed to migrate database: ", err)
	}
}
