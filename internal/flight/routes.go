package flight

import "github.com/gofiber/fiber/v2"

func RegisterRoutes(app *fiber.App) {
	flights := app.Group("/flights")
	flights.Get("/", GetFlights)
	flights.Post("/", CreateFlight)
	flights.Get("/:id", GetFlightByID)
	flights.Delete("/:id", DeleteFlight)
}
