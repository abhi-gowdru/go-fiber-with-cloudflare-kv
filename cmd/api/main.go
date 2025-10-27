package main

import (
	"go-fiber-with-cloudflare-kv/internal/dao"
	"go-fiber-with-cloudflare-kv/internal/handlers"
	"go-fiber-with-cloudflare-kv/internal/routes"
	"go-fiber-with-cloudflare-kv/internal/services"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	_ "github.com/joho/godotenv/autoload"
)

func main() {
	app := fiber.New()

	// Middleware
	app.Use(logger.New()) // <-- Logger middleware added

	// Initialize layers
	todoDAO := dao.NewTodoDAO()
	todoService := services.NewTodoService(todoDAO)
	todoHandler := handlers.NewTodoHandler(todoService)

	// Routes
	api := app.Group("/api")
	routes.TodoRoutes(api.Group("/todos"), todoHandler)

	// Health check
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Todo API is running")
	})

	log.Println("Server is running on http://localhost:3000")
	log.Fatal(app.Listen(":3000"))
}
