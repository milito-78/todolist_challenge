package services

import (
	"context"
	"time"

	"github.com/milito-78/todolist_challenge/domains"
	"github.com/milito-78/todolist_challenge/repositories/repository_contracts"
)

type TodoItemsService struct {
	repo repository_contracts.TodoItemRepository
}

func NewTodoItemsService(repo repository_contracts.TodoItemRepository) *TodoItemsService {
	return &TodoItemsService{repo: repo}
}

func (s *TodoItemsService) Create(ctx context.Context, description string, dueDate time.Time) (*domains.TodoItem, error) {
	item := &domains.TodoItem{
		Description: description,
		DueDate:     dueDate,
	}
	return s.repo.Create(ctx, item)
}

func (s *TodoItemsService) Update(ctx context.Context, item *domains.TodoItem) error {
	return s.repo.Update(ctx, item)
}

func (s *TodoItemsService) Delete(ctx context.Context, ID string) error {
	return s.repo.Delete(ctx, ID)
}

func (s *TodoItemsService) Paginate(ctx context.Context, filter domains.TodoItemFilter) (*domains.TodoItemList, error) {
	if filter.PerPage == 0 {
		filter.PerPage = 15
	}
	if filter.Page == 0 {
		filter.Page = 1
	}
	return s.repo.Paginate(ctx, filter)
}

func (s *TodoItemsService) Find(ctx context.Context, ID string) (*domains.TodoItem, error) {
	return s.repo.Find(ctx, ID)
}
