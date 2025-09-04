package mocks

import (
	"context"
	"sync"

	"github.com/milito-78/todolist_challenge/domains"
	"github.com/milito-78/todolist_challenge/repositories/repository_contracts"
)

// MockTodoItemRepository is a mock implementation of TodoItemRepository for testing
type MockTodoItemRepository struct {
	mu    sync.RWMutex
	items map[string]*domains.TodoItem

	// Mock control fields
	CreateFunc   func(ctx context.Context, item *domains.TodoItem) (*domains.TodoItem, error)
	UpdateFunc   func(ctx context.Context, item *domains.TodoItem) error
	DeleteFunc   func(ctx context.Context, ID string) error
	PaginateFunc func(ctx context.Context, filter domains.TodoItemFilter) (*domains.TodoItemList, error)
	FindFunc     func(ctx context.Context, ID string) (*domains.TodoItem, error)

	// Call tracking
	CreateCalls   []CreateCall
	UpdateCalls   []UpdateCall
	DeleteCalls   []DeleteCall
	PaginateCalls []PaginateCall
	FindCalls     []FindCall
}

type CreateCall struct {
	Ctx  context.Context
	Item *domains.TodoItem
}

type UpdateCall struct {
	Ctx  context.Context
	Item *domains.TodoItem
}

type DeleteCall struct {
	Ctx context.Context
	ID  string
}

type PaginateCall struct {
	Ctx    context.Context
	Filter domains.TodoItemFilter
}

type FindCall struct {
	Ctx context.Context
	ID  string
}

// NewMockTodoItemRepository creates a new mock repository
func NewMockTodoItemRepository() *MockTodoItemRepository {
	return &MockTodoItemRepository{
		items: make(map[string]*domains.TodoItem),
	}
}

// Ensure MockTodoItemRepository implements the interface
var _ repository_contracts.TodoItemRepository = (*MockTodoItemRepository)(nil)

func (m *MockTodoItemRepository) Create(ctx context.Context, item *domains.TodoItem) (*domains.TodoItem, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Track the call
	m.CreateCalls = append(m.CreateCalls, CreateCall{Ctx: ctx, Item: item})

	// Use custom function if provided
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, item)
	}

	// Default behavior: generate ID and store item
	if item.ID == "" {
		item.ID = generateMockID()
	}

	// Create a copy to avoid mutation issues
	created := &domains.TodoItem{
		ID:          item.ID,
		Description: item.Description,
		DueDate:     item.DueDate,
	}

	m.items[created.ID] = created
	return created, nil
}

func (m *MockTodoItemRepository) Update(ctx context.Context, item *domains.TodoItem) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Track the call
	m.UpdateCalls = append(m.UpdateCalls, UpdateCall{Ctx: ctx, Item: item})

	// Use custom function if provided
	if m.UpdateFunc != nil {
		return m.UpdateFunc(ctx, item)
	}

	// Default behavior: update if exists
	if _, exists := m.items[item.ID]; !exists {
		return &MockError{Message: "item not found"}
	}

	m.items[item.ID] = &domains.TodoItem{
		ID:          item.ID,
		Description: item.Description,
		DueDate:     item.DueDate,
	}

	return nil
}

func (m *MockTodoItemRepository) Delete(ctx context.Context, ID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Track the call
	m.DeleteCalls = append(m.DeleteCalls, DeleteCall{Ctx: ctx, ID: ID})

	// Use custom function if provided
	if m.DeleteFunc != nil {
		return m.DeleteFunc(ctx, ID)
	}

	// Default behavior: delete if exists
	if _, exists := m.items[ID]; !exists {
		return &MockError{Message: "item not found"}
	}

	delete(m.items, ID)
	return nil
}

func (m *MockTodoItemRepository) Paginate(ctx context.Context, filter domains.TodoItemFilter) (*domains.TodoItemList, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// Track the call
	m.PaginateCalls = append(m.PaginateCalls, PaginateCall{Ctx: ctx, Filter: filter})

	// Use custom function if provided
	if m.PaginateFunc != nil {
		return m.PaginateFunc(ctx, filter)
	}

	// Default behavior: return all items (simplified pagination)
	var items []*domains.TodoItem
	for _, item := range m.items {
		items = append(items, &domains.TodoItem{
			ID:          item.ID,
			Description: item.Description,
			DueDate:     item.DueDate,
		})
	}

	return &domains.TodoItemList{
		Data: items,
		Paginate: domains.Paginate{
			Offset:  filter.Page,
			Limit:   filter.PerPage,
			HasMore: false,
		},
	}, nil
}

func (m *MockTodoItemRepository) Find(ctx context.Context, ID string) (*domains.TodoItem, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// Track the call
	m.FindCalls = append(m.FindCalls, FindCall{Ctx: ctx, ID: ID})

	// Use custom function if provided
	if m.FindFunc != nil {
		return m.FindFunc(ctx, ID)
	}

	// Default behavior: return item if exists
	item, exists := m.items[ID]
	if !exists {
		return nil, &MockError{Message: "item not found"}
	}

	return &domains.TodoItem{
		ID:          item.ID,
		Description: item.Description,
		DueDate:     item.DueDate,
	}, nil
}

// Helper methods for testing

func (m *MockTodoItemRepository) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.items = make(map[string]*domains.TodoItem)
	m.CreateCalls = nil
	m.UpdateCalls = nil
	m.DeleteCalls = nil
	m.PaginateCalls = nil
	m.FindCalls = nil
}

func (m *MockTodoItemRepository) GetStoredItems() map[string]*domains.TodoItem {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make(map[string]*domains.TodoItem)
	for k, v := range m.items {
		result[k] = &domains.TodoItem{
			ID:          v.ID,
			Description: v.Description,
			DueDate:     v.DueDate,
		}
	}
	return result
}

// MockError represents an error from the mock repository
type MockError struct {
	Message string
}

func (e *MockError) Error() string {
	return e.Message
}

// generateMockID generates a simple mock ID for testing
func generateMockID() string {
	return "mock-id-12345"
}
