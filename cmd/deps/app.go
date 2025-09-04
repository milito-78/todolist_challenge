package deps

import (
	"context"

	"github.com/milito-78/todolist_challenge/configs"
	"github.com/milito-78/todolist_challenge/repositories"
	"github.com/milito-78/todolist_challenge/services"
)

type App struct {
	//config
	Config configs.Config

	//services
	TodoItemService *services.TodoItemsService
}

func New(ctx context.Context, r *Requirements) *App {
	//Resolve repositories
	todoItemRepository := repositories.NewTodoItemRepository(r.MysqlConnection)

	//Resolve Service
	todoItemService := services.NewTodoItemsService(todoItemRepository)

	return &App{
		Config:          r.Config,
		TodoItemService: todoItemService,
	}
}
