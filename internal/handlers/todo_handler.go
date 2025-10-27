package handlers

import (
	"go-fiber-with-cloudflare-kv/internal/services"

	"github.com/gofiber/fiber/v2"
)

type TodoHandler struct {
	service *services.TodoService
}

func NewTodoHandler(service *services.TodoService) *TodoHandler {
	return &TodoHandler{service: service}
}

func (h *TodoHandler) List(c *fiber.Ctx) error {
	todos, _ := h.service.List()
	return c.JSON(todos)
}

func (h *TodoHandler) Create(c *fiber.Ctx) error {
	type Request struct {
		Title string `json:"title"`
	}
	var body Request
	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid JSON"})
	}
	if body.Title == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Title required"})
	}

	todo := h.service.Create(body.Title)
	return c.Status(201).JSON(todo)
}

func (h *TodoHandler) Toggle(c *fiber.Ctx) error {
	id := c.Params("id")
	todo, ok := h.service.Toggle(id)
	if !ok {
		return c.Status(404).JSON(fiber.Map{"error": "Todo not found"})
	}
	return c.JSON(todo)
}

func (h *TodoHandler) Delete(c *fiber.Ctx) error {
	id := c.Params("id")
	h.service.Delete(id)
	return c.JSON(fiber.Map{"message": "Deleted successfully"})
}
