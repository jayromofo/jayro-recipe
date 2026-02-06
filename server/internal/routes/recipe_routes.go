package routes

import (
	"github.com/gofiber/fiber/v3"
	"github.com/jayromofo/jayro-recipe/internal/handlers"
)

func GetRecipeRoutes() fiber.Router {
	routes := fiber.New()

	routes.Get("/recipes", handlers.GetAllRecipes)
	routes.Get("/recipes/:id", handlers.GetRecipeByID)
	routes.Post("/recipes", handlers.CreateRecipe)
	routes.Patch("/recipes/:id", handlers.UpdateRecipe)
	routes.Delete("/recipes/:id", handlers.DeleteRecipe)
	return routes
}
