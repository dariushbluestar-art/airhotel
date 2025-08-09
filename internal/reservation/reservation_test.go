package reservation

import (
	"airhotel-api/database"
	"airhotel-api/internal/models"
	"testing"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB() {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}
	database.DB = db
	database.DB.AutoMigrate(&models.User{}, &models.Flight{}, &models.Reservation{})
}

func TestCreateReservation(t *testing.T) {
	setupTestDB()

	// ساخت کاربر تستی
	user := models.User{Name: "User 1", Email: "user1@example.com", Password: "hashed-pass"}
	if err := database.DB.Create(&user).Error; err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	// ساخت پرواز تستی
	flight := models.Flight{
		From:         "City A",
		To:           "City B",
		FlightNumber: "FL-001",
		Capacity:     10,
		BasePrice:    100,
		Tax:          10,
		Commission:   5,
	}
	if err := database.DB.Create(&flight).Error; err != nil {
		t.Fatalf("failed to create flight: %v", err)
	}

	// ساخت رزرو
	reservation := models.Reservation{
		UserID:     user.ID,
		FlightID:   flight.ID,
		Quantity:   2,
		TotalPrice: 2 * (flight.BasePrice + flight.Tax + flight.Commission),
		ReservedAt: time.Now(),
	}

	if err := database.DB.Create(&reservation).Error; err != nil {
		t.Fatalf("failed to create reservation: %v", err)
	}

	if reservation.ID == 0 {
		t.Fatalf("expected reservation ID to be set")
	}

	// خواندن رزرو به همراه user و flight
	var fetchedReservation models.Reservation
	if err := database.DB.Preload("User").Preload("Flight").First(&fetchedReservation, reservation.ID).Error; err != nil {
		t.Fatalf("failed to fetch reservation: %v", err)
	}

	if fetchedReservation.User.ID != user.ID {
		t.Errorf("expected user ID %d, got %d", user.ID, fetchedReservation.User.ID)
	}
	if fetchedReservation.Flight.ID != flight.ID {
		t.Errorf("expected flight ID %d, got %d", flight.ID, fetchedReservation.Flight.ID)
	}
}
