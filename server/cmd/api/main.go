package main

import (
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/static"
	"github.com/jayromofo/jayro-recipe/internal/handlers"
	"github.com/jayromofo/jayro-recipe/internal/routes"
)

func main() {

	app := fiber.New()

	app.Use(cors.New(cors.ConfigDefault))
	app.Get("/login", handlers.HandleLogin)
	app.Get("/auth/callback", handlers.HandleCallback)
	app.Get("/dashboard", handlers.Dashboard)
	api := app.Group("/api")
	v1 := api.Group("/v1")

	
	v1.Get("/*", static.New("./public"))
	
	routes.LoadAllRoutes(v1)


	app.Get("/", func(c fiber.Ctx) error {
		return c.SendString("Hello, World!")
	})

	log.Fatal(app.Listen(":3000"))
}
