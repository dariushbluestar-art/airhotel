package flight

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
	database.DB.AutoMigrate(&models.Flight{})
}

func TestFlightCRUD(t *testing.T) {
	setupTestDB()

	// Create
	flight := models.Flight{
		From:         "Tehran",
		To:           "Mashhad",
		FlightNumber: "TH-MHD-123",
		Capacity:     100,
		BasePrice:    100,
		Tax:          20,
		Commission:   10,
	}

	if err := database.DB.Create(&flight).Error; err != nil {
		t.Fatalf("failed to create flight: %v", err)
	}

	// Read
	var fetchedFlight models.Flight
	if err := database.DB.First(&fetchedFlight, flight.ID).Error; err != nil {
		t.Fatalf("failed to read flight: %v", err)
	}

	if fetchedFlight.FlightNumber != "TH-MHD-123" {
		t.Errorf("expected FlightNumber TH-MHD-123, got %s", fetchedFlight.FlightNumber)
	}

	// Update
	if err := database.DB.Model(&fetchedFlight).Update("Capacity", 120).Error; err != nil {
		t.Fatalf("failed to update flight: %v", err)
	}
	var updatedFlight models.Flight
	database.DB.First(&updatedFlight, flight.ID)
	if updatedFlight.Capacity != 120 {
		t.Errorf("expected Capacity 120, got %d", updatedFlight.Capacity)
	}

	// Delete
	if err := database.DB.Delete(&models.Flight{}, flight.ID).Error; err != nil {
		t.Fatalf("failed to delete flight: %v", err)
	}

	var count int64
	database.DB.Model(&models.Flight{}).Where("id = ?", flight.ID).Count(&count)
	if count != 0 {
		t.Errorf("flight not deleted")
	}
}
