package util

import "github.com/gofiber/fiber/v3"


func sendRequest(c fiber.Ctx, payload interface {}){
	c.JSON(payload)
}