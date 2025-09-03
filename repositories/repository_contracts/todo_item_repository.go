package repository_contracts

import (
	"context"

	"github.com/milito-78/todolist_challenge/domains"
)

type TodoItemRepository interface {
	Create(ctx context.Context, item *domains.TodoItem) (created *domains.TodoItem, err error)
	Update(ctx context.Context, item *domains.TodoItem) (err error)
	Delete(ctx context.Context, ID string) (err error)
	Paginate(ctx context.Context, filter domains.TodoItemFilter) (paginate *domains.TodoItemList, err error)
	Find(ctx context.Context, ID string) (item *domains.TodoItem, err error)
}
