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

// Create godoc
// @Summary Create a new todo item
// @Description Create a new todo item with description and due date
// @Tags todo-items
// @Accept json
// @Produce json
// @Param todo body requests.TodoCreateRequest true "Todo item data"
// @Success 201 {object} resources.TodoItemResponse "Todo item created successfully"
// @Failure 400 {object} resources.ErrorResponse "Bad request - invalid JSON"
// @Failure 422 {object} resources.ValidationErrorResponse "Validation failed"
// @Failure 500 {object} resources.ErrorResponse "Internal server error"
// @Router /todo [post]
// @Example requests.TodoCreateRequest {"description": "Complete project documentation", "due_date": "2024-12-31 23:59:59"}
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

// Update godoc
// @Summary Update an existing todo item
// @Description Update a todo item by its UUID with new description and due date
// @Tags todo-items
// @Accept json
// @Produce json
// @Param uuid path string true "Todo item UUID"
// @Param todo body requests.TodoUpdateRequest true "Updated todo item data"
// @Success 204 "No Content"
// @Failure 400 {object} resources.ErrorResponse
// @Failure 404 {object} resources.ErrorResponse
// @Failure 422 {object} resources.ValidationErrorResponse
// @Failure 500 {object} resources.ErrorResponse
// @Router /todo/{uuid} [put]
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

// Delete godoc
// @Summary Delete a todo item
// @Description Delete a todo item by its UUID
// @Tags todo-items
// @Accept json
// @Produce json
// @Param uuid path string true "Todo item UUID"
// @Success 204 "No Content"
// @Failure 400 {object} resources.ErrorResponse
// @Failure 404 {object} resources.ErrorResponse
// @Failure 500 {object} resources.ErrorResponse
// @Router /todo/{uuid} [delete]
func (t *TodoItemHandler) Delete(c echo.Context) error {
	id := c.Param("uuid")

	if err := t.service.Delete(c.Request().Context(), id); err != nil {
		return resources.ToEchoErrorResponse(c, err)
	}

	return c.NoContent(http.StatusNoContent)
}

// Show godoc
// @Summary Get a todo item by UUID
// @Description Get a single todo item by its UUID
// @Tags todo-items
// @Accept json
// @Produce json
// @Param uuid path string true "Todo item UUID"
// @Success 200 {object} resources.TodoItemResponse
// @Failure 400 {object} resources.ErrorResponse
// @Failure 404 {object} resources.ErrorResponse
// @Failure 500 {object} resources.ErrorResponse
// @Router /todo/{uuid} [get]
func (t *TodoItemHandler) Show(c echo.Context) error {
	id := c.Param("uuid")

	item, err := t.service.Find(c.Request().Context(), id)
	if err != nil {
		return resources.ToEchoErrorResponse(c, err)
	}

	return c.JSON(http.StatusOK, resources.NewTodoItemResponse(item, "Successful", true))
}

// List godoc
// @Summary List todo items with pagination and filtering
// @Description Get a paginated list of todo items with optional filters
// @Tags todo-items
// @Accept json
// @Produce json
// @Param description query string false "Filter by description"
// @Param due_date_from query string false "Filter by due date from (format: 2006-01-02 15:04:05)"
// @Param due_date_to query string false "Filter by due date to (format: 2006-01-02 15:04:05)"
// @Param page query int false "Page number" default(1)
// @Param per_page query int false "Items per page" default(15)
// @Success 200 {object} resources.TodoItemPaginateResponse
// @Failure 400 {object} resources.ErrorResponse
// @Failure 500 {object} resources.ErrorResponse
// @Router /todo [get]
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
