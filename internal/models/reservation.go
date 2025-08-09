package models

import "time"

type Reservation struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	UserID     uint      `json:"user_id"`
	FlightID   uint      `json:"flight_id"`
	Quantity   int       `json:"quantity"`
	TotalPrice float64   `json:"total_price"`
	ReservedAt time.Time `json:"reserved_at"`

	// ارتباط‌ها
	User   User   `gorm:"foreignKey:UserID"`
	Flight Flight `gorm:"foreignKey:FlightID"`
}
