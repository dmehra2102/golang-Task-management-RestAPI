package database

import (
	"github.com/dmehra2102/golang-Task-management-RestAPI/internal/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Initialize(databaseURL string) (*gorm.DB, error) {
	config := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	}

	// Open database connection
	db, err := gorm.Open(sqlite.Open(databaseURL), config)
	if err != nil {
		return nil, err
	}

	err = db.AutoMigrate(
		&models.User{},
		&models.Task{},
		&models.Category{},
	)
	if err != nil {
		return nil, err
	}

	seedData(db)

	return db, nil
}

func seedData(db *gorm.DB) {
	// Create default categories
	categories := []models.Category{
		{Name: "Personal", Description: "Personal tasks"},
		{Name: "Work", Description: "Work-related tasks"},
		{Name: "Shopping", Description: "Shopping lists"},
		{Name: "Health", Description: "Health and fitness"},
	}

	for _, category := range categories {
		var existingCategory models.Category
		if err := db.Where("name = ?", category.Name).First(&existingCategory).Error; err != nil {
			db.Create(&category)
		}
	}
}
