package reservation

import (
	"airhotel-api/database"
	"airhotel-api/internal/models"
	"time"

	"github.com/gofiber/fiber/v2"
)

func CreateReservation(c *fiber.Ctx) error {
	var input struct {
		FlightID uint `json:"flight_id"`
		Quantity int  `json:"quantity"`
	}

	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).SendString("ورودی نامعتبره")
	}

	userID_float, ok := c.Locals("user_id").(float64)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
	}
	userID := uint(userID_float)

	var flight models.Flight
	if err := database.DB.First(&flight, input.FlightID).Error; err != nil {
		return c.Status(404).SendString("پرواز پیدا نشد")
	}
	total := float64(input.Quantity) * (flight.BasePrice + flight.Tax + flight.Commission)

	res := models.Reservation{
		UserID:     userID,
		FlightID:   input.FlightID,
		Quantity:   input.Quantity,
		TotalPrice: total,
		ReservedAt: time.Now(),
	}

	// ۱. ابتدا رزرو را در دیتابیس ذخیره کن
	if err := database.DB.Create(&res).Error; err != nil {
		return c.Status(500).SendString("خطا در ذخیره رزرو")
	}

	// ۲. حالا همان رزرو ذخیره شده را به همراه اطلاعات User و Flight از دیتابیس بخوان
	// این کار باعث می‌شود پاسخ نهایی کامل باشد
	database.DB.Preload("User").Preload("Flight").First(&res, res.ID)

	// ۳. پاسخ کامل را به کاربر برگردان
	return c.Status(201).JSON(res)
}

// ... بقیه توابع بدون تغییر ...
func GetAllReservations(c *fiber.Ctx) error {
	var reservations []models.Reservation
	if err := database.DB.Preload("User").Preload("Flight").Find(&reservations).Error; err != nil {
		return c.Status(500).SendString("خطا در خواندن رزروها")
	}
	return c.JSON(reservations)
}
func GetReservationByID(c *fiber.Ctx) error {
	id := c.Params("id")
	var reservation models.Reservation
	if err := database.DB.Preload("User").Preload("Flight").First(&reservation, id).Error; err != nil {
		return c.Status(404).SendString("رزرو پیدا نشد")
	}
	return c.JSON(reservation)
}
func DeleteReservation(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := database.DB.Delete(&models.Reservation{}, id).Error; err != nil {
		return c.Status(500).SendString("خطا در حذف رزرو")
	}
	return c.SendString("رزرو حذف شد")
}
