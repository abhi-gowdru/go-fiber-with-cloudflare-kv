package services

import (
	"go-fiber-with-cloudflare-kv/internal/dao"
	"go-fiber-with-cloudflare-kv/internal/models"
	"time"

	"github.com/google/uuid"
)

type TodoService struct {
	dao *dao.TodoDAO
}

func NewTodoService(dao *dao.TodoDAO) *TodoService {
	return &TodoService{dao: dao}
}

func (s *TodoService) Create(title string) models.Todo {
	todo := models.Todo{
		ID:        uuid.New().String(),
		Title:     title,
		Completed: false,
		CreatedAt: time.Now(),
	}
	s.dao.Create(todo)
	return todo
}

func (s *TodoService) List() ([]models.Todo, error) {
	return s.dao.List()
}

func (s *TodoService) Toggle(id string) (models.Todo, bool) {
	todo, found := s.dao.Get(id)
	if !found {
		return models.Todo{}, false
	}
	todo.Completed = !todo.Completed
	s.dao.Create(todo)
	return todo, true
}

func (s *TodoService) Delete(id string) {
	s.dao.Delete(id)
}

