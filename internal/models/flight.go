package models

import "time"

type Flight struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	From         string    `json:"from"`
	To           string    `json:"to"`
	FlightNumber string    `json:"flight_number"`
	Departure    time.Time `json:"departure"`
	BasePrice    float64   `json:"base_price"`
	Tax          float64   `json:"tax"`
	Commission   float64   `json:"commission"`
	Capacity     int       `json:"capacity"`
	CreatedAt    time.Time `json:"created_at"`
}
