package main

import (
	"user-age-api/cmd/server/internal/routes"

	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("User Age API is running")
	})

	routes.Setup(app)

	app.Listen(":3000")
}
