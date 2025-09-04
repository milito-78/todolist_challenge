package resources

import (
	"time"

	"github.com/milito-78/todolist_challenge/domains"
)

type TodoItemResource struct {
	ID          string    `json:"id"`
	Description string    `json:"description"`
	DueDate     time.Time `json:"due_date"`
}

func NewTodoItemResource(todo *domains.TodoItem) *TodoItemResource {
	return &TodoItemResource{
		ID:          todo.ID,
		Description: todo.Description,
		DueDate:     todo.DueDate,
	}
}

type TodoItemResponse struct {
	Data *TodoItemResource `json:"data"`
	BaseResponse
}

func NewTodoItemResponse(todo *domains.TodoItem, message string, success bool) *TodoItemResponse {
	return &TodoItemResponse{
		Data: NewTodoItemResource(todo),
		BaseResponse: BaseResponse{
			Message: message,
			Success: success,
		},
	}
}

type TodoItemPaginateResponse struct {
	BaseResponse
	MetaData
	Data []*TodoItemResource
}

func NewTodoItemPaginateResponse(list *domains.TodoItemList) *TodoItemPaginateResponse {
	data := make([]*TodoItemResource, 0, len(list.Data))
	for _, todo := range list.Data {
		data = append(data, NewTodoItemResource(todo))
	}

	return &TodoItemPaginateResponse{
		BaseResponse: BaseResponse{
			Message: "Successful",
			Success: true,
		},
		MetaData: MetaData{
			Page:             list.Offset,
			PerPage:          list.Limit,
			NextPage:         list.HasMore,
			PrevPage:         list.Offset != 1,
			Count:            len(list.Data),
			IsSimplePaginate: list.HasMore,
		},
		Data: data,
	}
}
