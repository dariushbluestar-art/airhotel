package user

import "github.com/gofiber/fiber/v2"

func RegisterRoutes(app *fiber.App) {
	users := app.Group("/users")

	// مسیرهای ثابت باید اول تعریف شوند
	users.Post("/login", Login)
	users.Post("/", CreateUser)
	users.Get("/", GetUsers)

	// مسیرهای داینامیک که پارامتر دارند، بعد از آنها تعریف شوند
	users.Get("/:id", GetUserByID)
	users.Delete("/:id", DeleteUser)
}
