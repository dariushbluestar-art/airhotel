package flight

import (
	"airhotel-api/database"
	"airhotel-api/internal/models"
	"net/http"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func GetFlights(c *fiber.Ctx) error {
	var flights []models.Flight
	if err := database.DB.Find(&flights).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "خطا در خواندن پروازها",
		})
	}
	return c.JSON(flights)
}

func GetFlightByID(c *fiber.Ctx) error {
	id := c.Params("id")
	var flight models.Flight
	err := database.DB.First(&flight, id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{
				"status":  "fail",
				"message": "پرواز پیدا نشد",
			})
		}
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "خطا در دریافت اطلاعات پرواز",
		})
	}
	return c.JSON(flight)
}

func CreateFlight(c *fiber.Ctx) error {
	var flight models.Flight
	if err := c.BodyParser(&flight); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"status":  "fail",
			"message": "اطلاعات نامعتبر",
		})
	}

	// در صورت نیاز، می‌توانید اعتبارسنجی فیلدها اینجا اضافه کنید

	if err := database.DB.Create(&flight).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "خطا در ذخیره پرواز",
		})
	}
	return c.Status(http.StatusCreated).JSON(flight)
}

func DeleteFlight(c *fiber.Ctx) error {
	id := c.Params("id")
	parsedID, err := strconv.Atoi(id)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"status":  "fail",
			"message": "شناسه نامعتبر است",
		})
	}

	result := database.DB.Delete(&models.Flight{}, parsedID)
	if result.RowsAffected == 0 {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"status":  "fail",
			"message": "پرواز پیدا نشد",
		})
	} else if result.Error != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "خطا در حذف پرواز",
		})
	}
	return c.JSON(fiber.Map{
		"status":  "success",
		"message": "پرواز حذف شد",
	})
}
