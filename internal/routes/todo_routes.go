package routes

import (
	"go-fiber-with-cloudflare-kv/internal/handlers"

	"github.com/gofiber/fiber/v2"
)

func TodoRoutes(app fiber.Router, handler *handlers.TodoHandler) {
	app.Get("/", handler.List)
	app.Post("/", handler.Create)
	app.Put("/:id", handler.Toggle)
	app.Delete("/:id", handler.Delete)
}
