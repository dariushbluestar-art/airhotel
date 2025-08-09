package main

import (
	"airhotel-api/database"
	flight "airhotel-api/internal/flight"
	"airhotel-api/internal/models"
	reservation "airhotel-api/internal/reservation"
	user "airhotel-api/internal/user"
	"airhotel-api/utils"
	"errors"
	"log"

	_ "airhotel-api/docs"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"
)

// @title AirHotel API
// @version 1.0
// @description This is the API for the AirHotel booking service.
// @contact.name API Support
// @contact.email support@example.com
// @host localhost:3000
// @BasePath /
func customErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	status := "error" // متغیر اصلی در اینجا تعریف می‌شود
	message := "مشکلی در سرور رخ داده است"

	var e *fiber.Error
	var ve validator.ValidationErrors

	if errors.As(err, &ve) {
		code = fiber.StatusUnprocessableEntity
		status = "fail" // تغییر کلیدی: از = به جای := استفاده می‌کنیم تا متغیر اصلی آپدیت شود
		message = "اطلاعات ورودی نامعتبر است. لطفاً ورودی‌ها را چک کنید."
	} else if errors.As(err, &e) {
		code = e.Code
		message = e.Message
	}

	errorResponse := utils.ErrorResponse{
		Status:  status,
		Message: message,
	}

	return c.Status(code).JSON(errorResponse)
}

func startLogListener() {
	go func() {
		for logMsg := range user.LogChannel {
			log.Println("CHANNEL LOG:", logMsg)
		}
	}()
}

func main() {
	app := fiber.New(fiber.Config{
		ErrorHandler: customErrorHandler,
	})

	database.Connect()
	database.DB.AutoMigrate(&models.Flight{}, &models.User{}, &models.Reservation{})

	startLogListener()

	app.Get("/swagger/*", swagger.HandlerDefault)

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("AirHotel API آماده است ✈️🏨")
	})

	flight.RegisterRoutes(app)
	reservation.RegisterRoutes(app)
	user.RegisterRoutes(app)

	app.Listen(":3000")
}
