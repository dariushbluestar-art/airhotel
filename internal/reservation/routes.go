package reservation

import (
	"airhotel-api/internal/middleware" // ۱. ایمپورت کردن پکیج middleware
	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(app *fiber.App) {
	// ۲. اضافه کردن نگهبان به گروه مسیر
	// این خط باعث می‌شود تمام مسیرهای این گروه (Get, Post, ...) ابتدا از این نگهبان عبور کنند
	r := app.Group("/reservations", middleware.AuthRequired)

	// بقیه کد بدون تغییر باقی می‌ماند
	r.Post("/", CreateReservation)
	r.Get("/", GetAllReservations)
	r.Get("/:id", GetReservationByID)
	r.Delete("/:id", DeleteReservation)
}
