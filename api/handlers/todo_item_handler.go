package handlers

import (
	"fmt"
	"net/http"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
	"github.com/milito-78/todolist_challenge/api/requests"
	"github.com/milito-78/todolist_challenge/api/resources"
	"github.com/milito-78/todolist_challenge/domains"
	"github.com/milito-78/todolist_challenge/errors"
	"github.com/milito-78/todolist_challenge/services"
)

type TodoItemHandler struct {
	service *services.TodoItemsService
}

func NewTodoItemHandler(service *services.TodoItemsService) *TodoItemHandler {
	return &TodoItemHandler{service: service}
}

func (t *TodoItemHandler) Create(c echo.Context) error {
	req := requests.TodoCreateRequest{}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, resources.NewError("Bad Request", err.(*echo.HTTPError).Message.(string)))
	}

	if err := c.Validate(req); err != nil {
		return resources.ToEchoErrorResponse(c, errors.NewBindingRequestError(err.(validator.ValidationErrors)))
	}

	item, err := t.service.Create(c.Request().Context(), req.Description, time.Time(req.DueDate))
	if err != nil {
		return resources.ToEchoErrorResponse(c, err)
	}

	return c.JSON(http.StatusCreated, resources.NewTodoItemResponse(item, "Item was created successfully", true))
}

func (t *TodoItemHandler) Update(c echo.Context) error {
	id := c.Param("uuid")
	req := requests.TodoUpdateRequest{}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, resources.NewError("Bad Request", err.(*echo.HTTPError).Message.(string)))
	}

	if err := c.Validate(req); err != nil {
		return resources.ToEchoErrorResponse(c, errors.NewBindingRequestError(err.(validator.ValidationErrors)))
	}

	item := &domains.TodoItem{
		ID:          id,
		Description: req.Description,
		DueDate:     time.Time(req.DueDate),
	}

	if err := t.service.Update(c.Request().Context(), item); err != nil {
		return resources.ToEchoErrorResponse(c, err)
	}

	return c.NoContent(http.StatusNoContent)
}

func (t *TodoItemHandler) Delete(c echo.Context) error {
	id := c.Param("uuid")

	if err := t.service.Delete(c.Request().Context(), id); err != nil {
		return resources.ToEchoErrorResponse(c, err)
	}

	return c.NoContent(http.StatusNoContent)
}

func (t *TodoItemHandler) Show(c echo.Context) error {
	id := c.Param("uuid")

	item, err := t.service.Find(c.Request().Context(), id)
	if err != nil {
		return resources.ToEchoErrorResponse(c, err)
	}

	return c.JSON(http.StatusOK, resources.NewTodoItemResponse(item, "Successful", true))
}

func (t *TodoItemHandler) List(c echo.Context) error {
	var filter requests.TodoItemFilterRequest
	if err := c.Bind(&filter); err != nil {
		return c.JSON(http.StatusBadRequest, resources.NewError("Bad Request", err.(*echo.HTTPError).Message.(string)))
	}
	fmt.Println(time.Time(filter.DueDateFrom).IsZero())
	items, err := t.service.Paginate(c.Request().Context(), domains.TodoItemFilter{
		Description: filter.Description,
		DueDateFrom: time.Time(filter.DueDateFrom),
		DueDateTo:   time.Time(filter.DueDateTo),
		Page:        filter.Page,
		PerPage:     filter.PerPage,
	})
	if err != nil {
		return resources.ToEchoErrorResponse(c, err)
	}

	return c.JSON(http.StatusOK, resources.NewTodoItemPaginateResponse(items))
}
