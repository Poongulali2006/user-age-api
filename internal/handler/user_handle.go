package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	"user-age-api/internal/models"
	"user-age-api/internal/service"
)

var users []models.User
var id = 1

func CreateUser(c *fiber.Ctx) error {
	user := new(models.User)
	c.BodyParser(user)

	user.ID = id
	id++
	users = append(users, *user)

	return c.JSON(user)
}

func GetUser(c *fiber.Ctx) error {
	userId, _ := strconv.Atoi(c.Params("id"))

	for _, user := range users {
		if user.ID == userId {
			user.Age = service.CalculateAge(user.DOB)
			return c.JSON(user)
		}
	}
	return c.Status(404).SendString("User not found")
}

func GetAllUsers(c *fiber.Ctx) error {
	for i := range users {
		users[i].Age = service.CalculateAge(users[i].DOB)
	}
	return c.JSON(users)
}
