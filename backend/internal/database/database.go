package database

import (
	"fmt"
	"log"

	"github.com/spaciery/lcms/internal/config"
	"github.com/spaciery/lcms/internal/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Initialize(cfg *config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		cfg.Database.Host,
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Name,
		cfg.Database.Port,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %v", err)
	}

	// Auto-migrate
	err = db.AutoMigrate(&models.User{}, &models.Case{}, &models.Document{})
	if err != nil {
		return nil, fmt.Errorf("failed to migrate database: %v", err)
	}

	// Create admin user
	createAdminUser(db)

	return db, nil
}

func createAdminUser(db *gorm.DB) {
	var adminUser models.User
	result := db.Where("email = ?", "admin@lcms.com").First(&adminUser)
	if result.Error == gorm.ErrRecordNotFound {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
		admin := models.User{
			Email:     "admin@lcms.com",
			Password:  string(hashedPassword),
			FirstName: "System",
			LastName:  "Administrator",
			Role:      "admin",
		}
		db.Create(&admin)
		log.Println("Admin user created: admin@lcms.com / admin123")
	}
}
