package handlers

import (
	"github.com/milito-78/todolist_challenge/cmd/deps"
)

type Handler struct {
	TodoItemHandler *TodoItemHandler
}

func NewHandler(app *deps.App) *Handler {
	return &Handler{
		//Handlers
		TodoItemHandler: NewTodoItemHandler(app.TodoItemService),
	}
}
