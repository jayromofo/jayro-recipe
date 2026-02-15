package handlers

import "github.com/gofiber/fiber/v3"

func GetAllUsers(c fiber.Ctx)  {
	c.JSON("Get all users")
}


func GetUserById(c fiber.Ctx)  {
	c.JSON("Get user by id")
}


func CreateUser(c fiber.Ctx)  {
	c.JSON("Create new user")
}


func UpdateUserById(c fiber.Ctx)  {
	c.JSON("Update user by id")
	
}

func DeleteUserById(c fiber.Ctx)  {
	c.JSON("Delete user by id")
}

func Dashboard(c fiber.Ctx) {
	c.JSON("On the dashboard")
}
