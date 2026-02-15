package handlers

import (
	"github.com/gofiber/fiber/v3"
	model "github.com/jayromofo/jayro-recipe/internal/models"
)

type RecipePayload struct {

}

func CreateSeed() model.Recipe {


	return model.Recipe{
		ID: "10",
		Name: "Pepperoni Pizza",
		Description: "A good ol, pepperoni pizza",
		ThumbImg: "pepperoni-pizza",
	}
}

func GetAllRecipes(c fiber.Ctx) error {
	return c.SendString("Get all recipes")
}

func GetRecipeByID(c fiber.Ctx) error {
	id := c.Params("id")
	sampleRecipe := model.Recipe{
		ID: "10",
		Name: "Pepperoni Pizza",
		Description: "A good ol, pepperoni pizza",
		ThumbImg: "pepperoni-pizza",
	}
	
	if sampleRecipe.ID == id {
		return c.JSON(sampleRecipe)
	} else {
		return c.JSON(&fiber.Map{
			"status": "error",
			"message": "User not found",
		})
	}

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
