package routes

import (
	"github.com/gofiber/fiber/v2"
	"user-age-api/internal/handler"
)

func Setup(app *fiber.App) {
	app.Post("/users", handler.CreateUser)
	app.Get("/users/:id", handler.GetUser)
	app.Get("/users", handler.GetAllUsers)
}
