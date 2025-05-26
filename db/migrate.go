package db

import (
	"log"

	"github.com/Ashu-tosh-Kr/ashucli/models"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) {
	err := db.AutoMigrate(
		&models.User{}, // add all your models here
		// &Product{},
		// &Order{},
	)
	if err != nil {
		log.Fatalf("Failed to migrate database schema: %v", err)
	}
	log.Println("Database migrated successfully")
}
