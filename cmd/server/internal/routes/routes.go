package routes

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
)

// ---------------- MODELS ----------------

type User struct {
	ID   int
	Name string
	Dob  time.Time
}

type CreateUserRequest struct {
	Name string `json:"name"`
	Dob  string `json:"dob"`
}

type UserResponse struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Dob  string `json:"dob"`
	Age  int    `json:"age"`
}

// ---------------- IN-MEMORY STORE ----------------

var users = make(map[int]User)
var nextID = 1

// ---------------- ROUTES SETUP ----------------

func Setup(app *fiber.App) {

	// ---------- CREATE USER ----------
	app.Post("/users", func(c *fiber.Ctx) error {
		var req CreateUserRequest

		if err := c.BodyParser(&req); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "invalid JSON"})
		}

		if req.Name == "" || req.Dob == "" {
			return c.Status(400).JSON(fiber.Map{"error": "name and dob required"})
		}

		dob, err := time.Parse("2006-01-02", req.Dob)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "dob must be YYYY-MM-DD"})
		}

		user := User{
			ID:   nextID,
			Name: req.Name,
			Dob:  dob,
		}

		users[nextID] = user
		nextID++

		return c.Status(201).JSON(fiber.Map{
			"id":   user.ID,
			"name": user.Name,
			"dob":  user.Dob.Format("2006-01-02"),
		})
	})

	// ---------- GET USER BY ID ----------
	app.Get("/users/:id", func(c *fiber.Ctx) error {
		id, err := strconv.Atoi(c.Params("id"))
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "invalid id"})
		}

		user, ok := users[id]
		if !ok {
			return c.Status(404).JSON(fiber.Map{"error": "user not found"})
		}

		return c.JSON(UserResponse{
			ID:   user.ID,
			Name: user.Name,
			Dob:  user.Dob.Format("2006-01-02"),
			Age:  calculateAge(user.Dob),
		})
	})

	// ---------- LIST USERS ----------
	app.Get("/users", func(c *fiber.Ctx) error {
		var list []UserResponse

		for _, user := range users {
			list = append(list, UserResponse{
				ID:   user.ID,
				Name: user.Name,
				Dob:  user.Dob.Format("2006-01-02"),
				Age:  calculateAge(user.Dob),
			})
		}

		return c.JSON(list)
	})

	// ---------- UPDATE USER ----------
	app.Put("/users/:id", func(c *fiber.Ctx) error {
		id, err := strconv.Atoi(c.Params("id"))
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "invalid id"})
		}

		var req CreateUserRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "invalid JSON"})
		}

		user, ok := users[id]
		if !ok {
			return c.Status(404).JSON(fiber.Map{"error": "user not found"})
		}

		dob, err := time.Parse("2006-01-02", req.Dob)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "dob must be YYYY-MM-DD"})
		}

		user.Name = req.Name
		user.Dob = dob
		users[id] = user

		return c.JSON(fiber.Map{
			"id":   user.ID,
			"name": user.Name,
			"dob":  user.Dob.Format("2006-01-02"),
		})
	})

	// ---------- DELETE USER ----------
	app.Delete("/users/:id", func(c *fiber.Ctx) error {
		id, err := strconv.Atoi(c.Params("id"))
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "invalid id"})
		}

		if _, ok := users[id]; !ok {
			return c.Status(404).JSON(fiber.Map{"error": "user not found"})
		}

		delete(users, id)
		return c.SendStatus(204)
	})
}

// ---------------- AGE CALCULATION ----------------

func calculateAge(dob time.Time) int {
	now := time.Now()
	age := now.Year() - dob.Year()

	if now.Month() < dob.Month() ||
		(now.Month() == dob.Month() && now.Day() < dob.Day()) {
		age--
	}
	return age
}
