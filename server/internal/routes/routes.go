package routes

import "github.com/gofiber/fiber/v3"


func LoadAllRoutes(r fiber.Router){	
	LoadUserRoutes(r)
	LoadRecipeRoutes(r)
	LoadAuthRoutes(r)
}