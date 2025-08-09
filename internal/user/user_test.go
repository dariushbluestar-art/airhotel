package user

import (
	"airhotel-api/database"
	"airhotel-api/internal/models"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB() {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}
	database.DB = db
	database.DB.AutoMigrate(&models.User{})
}

func TestCreateUser(t *testing.T) {
	setupTestDB()

	user := models.User{
		Name:     "Test User",
		Email:    "test@example.com",
		Password: "hashed-password",
	}

	if err := database.DB.Create(&user).Error; err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	if user.ID == 0 {
		t.Fatalf("expected user ID to be set")
	}
}
