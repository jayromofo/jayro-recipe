package handlers

import "github.com/gofiber/fiber/v3"

func GetAllRecipes(c fiber.Ctx) error {
	return c.SendString("Get all recipes")
}

func GetRecipeByID(c fiber.Ctx) error {
	return c.SendString("Get recipe by ID")
}

func CreateRecipe(c fiber.Ctx) error {
	return c.SendString("Create a new recipe")
}

func UpdateRecipe(c fiber.Ctx) error {
	return c.SendString("Update recipe by ID")
}

func DeleteRecipe(c fiber.Ctx) error {
	return c.SendString("Delete recipe by ID")
}
