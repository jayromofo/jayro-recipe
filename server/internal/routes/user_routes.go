package routes

import (
	"github.com/gofiber/fiber/v3"
	"github.com/jayromofo/jayro-recipe/internal/handlers"
)

func LoadUserRoutes(r fiber.Router) {
	r.Get("/user", handlers.GetAllUsers)
	r.Get("/user/:id", handlers.GetUserById)
	r.Post("/user", handlers.CreateUser)
	r.Patch("/user/:id", handlers.UpdateUserById)
	r.Delete("/user/:id", handlers.DeleteUserById)
}