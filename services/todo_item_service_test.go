package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/milito-78/todolist_challenge/domains"
	"github.com/milito-78/todolist_challenge/repositories/mocks"
)

func TestTodoItemsService_Create(t *testing.T) {
	tests := []struct {
		name        string
		description string
		dueDate     time.Time
		mockSetup   func(*mocks.MockTodoItemRepository)
		wantErr     bool
		wantItem    *domains.TodoItem
		errCheck    func(error) bool
	}{
		{
			name:        "successful creation",
			description: "Test todo item",
			dueDate:     time.Date(2024, 12, 31, 23, 59, 59, 0, time.UTC),
			mockSetup: func(mock *mocks.MockTodoItemRepository) {
				mock.CreateFunc = func(ctx context.Context, item *domains.TodoItem) (*domains.TodoItem, error) {
					item.ID = "test-id-123"
					return item, nil
				}
			},
			wantErr: false,
			wantItem: &domains.TodoItem{
				ID:          "test-id-123",
				Description: "Test todo item",
				DueDate:     time.Date(2024, 12, 31, 23, 59, 59, 0, time.UTC),
			},
		},
		{
			name:        "empty description",
			description: "",
			dueDate:     time.Date(2024, 12, 31, 23, 59, 59, 0, time.UTC),
			mockSetup: func(mock *mocks.MockTodoItemRepository) {
				mock.CreateFunc = func(ctx context.Context, item *domains.TodoItem) (*domains.TodoItem, error) {
					item.ID = "test-id-124"
					return item, nil
				}
			},
			wantErr: false,
			wantItem: &domains.TodoItem{
				ID:          "test-id-124",
				Description: "",
				DueDate:     time.Date(2024, 12, 31, 23, 59, 59, 0, time.UTC),
			},
		},
		{
			name:        "repository error",
			description: "Test todo item",
			dueDate:     time.Date(2024, 12, 31, 23, 59, 59, 0, time.UTC),
			mockSetup: func(mock *mocks.MockTodoItemRepository) {
				mock.CreateFunc = func(ctx context.Context, item *domains.TodoItem) (*domains.TodoItem, error) {
					return nil, errors.New("database connection failed")
				}
			},
			wantErr: true,
			errCheck: func(err error) bool {
				return err.Error() == "database connection failed"
			},
		},
		{
			name:        "zero time due date",
			description: "Test todo item with zero time",
			dueDate:     time.Time{},
			mockSetup: func(mock *mocks.MockTodoItemRepository) {
				mock.CreateFunc = func(ctx context.Context, item *domains.TodoItem) (*domains.TodoItem, error) {
					item.ID = "test-id-125"
					return item, nil
				}
			},
			wantErr: false,
			wantItem: &domains.TodoItem{
				ID:          "test-id-125",
				Description: "Test todo item with zero time",
				DueDate:     time.Time{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			mockRepo := mocks.NewMockTodoItemRepository()
			tt.mockSetup(mockRepo)

			service := NewTodoItemsService(mockRepo)
			ctx := context.Background()

			// Execute
			got, err := service.Create(ctx, tt.description, tt.dueDate)

			// Assert
			if tt.wantErr {
				if err == nil {
					t.Errorf("TodoItemsService.Create() expected error, got nil")
					return
				}
				if tt.errCheck != nil && !tt.errCheck(err) {
					t.Errorf("TodoItemsService.Create() error check failed, got error: %v", err)
				}
				return
			}

			if err != nil {
				t.Errorf("TodoItemsService.Create() unexpected error = %v", err)
				return
			}

			if got == nil {
				t.Errorf("TodoItemsService.Create() returned nil item")
				return
			}

			// Check the returned item
			if got.ID != tt.wantItem.ID {
				t.Errorf("TodoItemsService.Create() ID = %v, want %v", got.ID, tt.wantItem.ID)
			}
			if got.Description != tt.wantItem.Description {
				t.Errorf("TodoItemsService.Create() Description = %v, want %v", got.Description, tt.wantItem.Description)
			}
			if !got.DueDate.Equal(tt.wantItem.DueDate) {
				t.Errorf("TodoItemsService.Create() DueDate = %v, want %v", got.DueDate, tt.wantItem.DueDate)
			}

			// Verify repository was called correctly
			if len(mockRepo.CreateCalls) != 1 {
				t.Errorf("Expected 1 call to Create, got %d", len(mockRepo.CreateCalls))
				return
			}

			call := mockRepo.CreateCalls[0]
			if call.Ctx != ctx {
				t.Errorf("Create called with wrong context")
			}
			if call.Item.Description != tt.description {
				t.Errorf("Create called with wrong description: got %v, want %v", call.Item.Description, tt.description)
			}
			if !call.Item.DueDate.Equal(tt.dueDate) {
				t.Errorf("Create called with wrong due date: got %v, want %v", call.Item.DueDate, tt.dueDate)
			}
		})
	}
}

func TestTodoItemsService_Update(t *testing.T) {
	tests := []struct {
		name      string
		item      *domains.TodoItem
		mockSetup func(*mocks.MockTodoItemRepository)
		wantErr   bool
		errCheck  func(error) bool
	}{
		{
			name: "successful update",
			item: &domains.TodoItem{
				ID:          "test-id-123",
				Description: "Updated todo item",
				DueDate:     time.Date(2024, 12, 31, 23, 59, 59, 0, time.UTC),
			},
			mockSetup: func(mock *mocks.MockTodoItemRepository) {
				mock.UpdateFunc = func(ctx context.Context, item *domains.TodoItem) error {
					return nil
				}
			},
			wantErr: false,
		},
		{
			name: "repository error",
			item: &domains.TodoItem{
				ID:          "test-id-123",
				Description: "Updated todo item",
				DueDate:     time.Date(2024, 12, 31, 23, 59, 59, 0, time.UTC),
			},
			mockSetup: func(mock *mocks.MockTodoItemRepository) {
				mock.UpdateFunc = func(ctx context.Context, item *domains.TodoItem) error {
					return errors.New("item not found")
				}
			},
			wantErr: true,
			errCheck: func(err error) bool {
				return err.Error() == "item not found"
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			mockRepo := mocks.NewMockTodoItemRepository()
			tt.mockSetup(mockRepo)

			service := NewTodoItemsService(mockRepo)
			ctx := context.Background()

			// Execute
			err := service.Update(ctx, tt.item)

			// Assert
			if tt.wantErr {
				if err == nil {
					t.Errorf("TodoItemsService.Update() expected error, got nil")
					return
				}
				if tt.errCheck != nil && !tt.errCheck(err) {
					t.Errorf("TodoItemsService.Update() error check failed, got error: %v", err)
				}
				return
			}

			if err != nil {
				t.Errorf("TodoItemsService.Update() unexpected error = %v", err)
				return
			}

			// Verify repository was called correctly
			if len(mockRepo.UpdateCalls) != 1 {
				t.Errorf("Expected 1 call to Update, got %d", len(mockRepo.UpdateCalls))
				return
			}

			call := mockRepo.UpdateCalls[0]
			if call.Ctx != ctx {
				t.Errorf("Update called with wrong context")
			}
			if call.Item != tt.item {
				t.Errorf("Update called with wrong item")
			}
		})
	}
}

func TestTodoItemsService_Delete(t *testing.T) {
	tests := []struct {
		name      string
		id        string
		mockSetup func(*mocks.MockTodoItemRepository)
		wantErr   bool
		errCheck  func(error) bool
	}{
		{
			name: "successful delete",
			id:   "test-id-123",
			mockSetup: func(mock *mocks.MockTodoItemRepository) {
				mock.DeleteFunc = func(ctx context.Context, ID string) error {
					return nil
				}
			},
			wantErr: false,
		},
		{
			name: "repository error",
			id:   "nonexistent-id",
			mockSetup: func(mock *mocks.MockTodoItemRepository) {
				mock.DeleteFunc = func(ctx context.Context, ID string) error {
					return errors.New("item not found")
				}
			},
			wantErr: true,
			errCheck: func(err error) bool {
				return err.Error() == "item not found"
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			mockRepo := mocks.NewMockTodoItemRepository()
			tt.mockSetup(mockRepo)

			service := NewTodoItemsService(mockRepo)
			ctx := context.Background()

			// Execute
			err := service.Delete(ctx, tt.id)

			// Assert
			if tt.wantErr {
				if err == nil {
					t.Errorf("TodoItemsService.Delete() expected error, got nil")
					return
				}
				if tt.errCheck != nil && !tt.errCheck(err) {
					t.Errorf("TodoItemsService.Delete() error check failed, got error: %v", err)
				}
				return
			}

			if err != nil {
				t.Errorf("TodoItemsService.Delete() unexpected error = %v", err)
				return
			}

			// Verify repository was called correctly
			if len(mockRepo.DeleteCalls) != 1 {
				t.Errorf("Expected 1 call to Delete, got %d", len(mockRepo.DeleteCalls))
				return
			}

			call := mockRepo.DeleteCalls[0]
			if call.Ctx != ctx {
				t.Errorf("Delete called with wrong context")
			}
			if call.ID != tt.id {
				t.Errorf("Delete called with wrong ID: got %v, want %v", call.ID, tt.id)
			}
		})
	}
}

func TestTodoItemsService_Find(t *testing.T) {
	tests := []struct {
		name      string
		id        string
		mockSetup func(*mocks.MockTodoItemRepository)
		wantErr   bool
		wantItem  *domains.TodoItem
		errCheck  func(error) bool
	}{
		{
			name: "successful find",
			id:   "test-id-123",
			mockSetup: func(mock *mocks.MockTodoItemRepository) {
				mock.FindFunc = func(ctx context.Context, ID string) (*domains.TodoItem, error) {
					return &domains.TodoItem{
						ID:          "test-id-123",
						Description: "Found todo item",
						DueDate:     time.Date(2024, 12, 31, 23, 59, 59, 0, time.UTC),
					}, nil
				}
			},
			wantErr: false,
			wantItem: &domains.TodoItem{
				ID:          "test-id-123",
				Description: "Found todo item",
				DueDate:     time.Date(2024, 12, 31, 23, 59, 59, 0, time.UTC),
			},
		},
		{
			name: "item not found",
			id:   "nonexistent-id",
			mockSetup: func(mock *mocks.MockTodoItemRepository) {
				mock.FindFunc = func(ctx context.Context, ID string) (*domains.TodoItem, error) {
					return nil, errors.New("item not found")
				}
			},
			wantErr: true,
			errCheck: func(err error) bool {
				return err.Error() == "item not found"
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			mockRepo := mocks.NewMockTodoItemRepository()
			tt.mockSetup(mockRepo)

			service := NewTodoItemsService(mockRepo)
			ctx := context.Background()

			// Execute
			got, err := service.Find(ctx, tt.id)

			// Assert
			if tt.wantErr {
				if err == nil {
					t.Errorf("TodoItemsService.Find() expected error, got nil")
					return
				}
				if tt.errCheck != nil && !tt.errCheck(err) {
					t.Errorf("TodoItemsService.Find() error check failed, got error: %v", err)
				}
				return
			}

			if err != nil {
				t.Errorf("TodoItemsService.Find() unexpected error = %v", err)
				return
			}

			if got == nil {
				t.Errorf("TodoItemsService.Find() returned nil item")
				return
			}

			// Check the returned item
			if got.ID != tt.wantItem.ID {
				t.Errorf("TodoItemsService.Find() ID = %v, want %v", got.ID, tt.wantItem.ID)
			}
			if got.Description != tt.wantItem.Description {
				t.Errorf("TodoItemsService.Find() Description = %v, want %v", got.Description, tt.wantItem.Description)
			}
			if !got.DueDate.Equal(tt.wantItem.DueDate) {
				t.Errorf("TodoItemsService.Find() DueDate = %v, want %v", got.DueDate, tt.wantItem.DueDate)
			}

			// Verify repository was called correctly
			if len(mockRepo.FindCalls) != 1 {
				t.Errorf("Expected 1 call to Find, got %d", len(mockRepo.FindCalls))
				return
			}

			call := mockRepo.FindCalls[0]
			if call.Ctx != ctx {
				t.Errorf("Find called with wrong context")
			}
			if call.ID != tt.id {
				t.Errorf("Find called with wrong ID: got %v, want %v", call.ID, tt.id)
			}
		})
	}
}

func TestTodoItemsService_Paginate(t *testing.T) {
	tests := []struct {
		name      string
		filter    domains.TodoItemFilter
		mockSetup func(*mocks.MockTodoItemRepository)
		wantErr   bool
		wantList  *domains.TodoItemList
		errCheck  func(error) bool
	}{
		{
			name: "successful pagination with default values",
			filter: domains.TodoItemFilter{
				Description: "test",
			},
			mockSetup: func(mock *mocks.MockTodoItemRepository) {
				mock.PaginateFunc = func(ctx context.Context, filter domains.TodoItemFilter) (*domains.TodoItemList, error) {
					return &domains.TodoItemList{
						Data: []*domains.TodoItem{
							{
								ID:          "test-id-123",
								Description: "Test item 1",
								DueDate:     time.Date(2024, 12, 31, 23, 59, 59, 0, time.UTC),
							},
						},
						Paginate: domains.Paginate{
							Offset:  1,
							Limit:   15,
							HasMore: false,
						},
					}, nil
				}
			},
			wantErr: false,
			wantList: &domains.TodoItemList{
				Data: []*domains.TodoItem{
					{
						ID:          "test-id-123",
						Description: "Test item 1",
						DueDate:     time.Date(2024, 12, 31, 23, 59, 59, 0, time.UTC),
					},
				},
				Paginate: domains.Paginate{
					Offset:  1,
					Limit:   15,
					HasMore: false,
				},
			},
		},
		{
			name: "pagination with custom values",
			filter: domains.TodoItemFilter{
				Description: "test",
				Page:        2,
				PerPage:     10,
			},
			mockSetup: func(mock *mocks.MockTodoItemRepository) {
				mock.PaginateFunc = func(ctx context.Context, filter domains.TodoItemFilter) (*domains.TodoItemList, error) {
					return &domains.TodoItemList{
						Data: []*domains.TodoItem{},
						Paginate: domains.Paginate{
							Offset:  2,
							Limit:   10,
							HasMore: false,
						},
					}, nil
				}
			},
			wantErr: false,
			wantList: &domains.TodoItemList{
				Data: []*domains.TodoItem{},
				Paginate: domains.Paginate{
					Offset:  2,
					Limit:   10,
					HasMore: false,
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			mockRepo := mocks.NewMockTodoItemRepository()
			tt.mockSetup(mockRepo)

			service := NewTodoItemsService(mockRepo)
			ctx := context.Background()

			// Execute
			got, err := service.Paginate(ctx, tt.filter)

			// Assert
			if tt.wantErr {
				if err == nil {
					t.Errorf("TodoItemsService.Paginate() expected error, got nil")
					return
				}
				if tt.errCheck != nil && !tt.errCheck(err) {
					t.Errorf("TodoItemsService.Paginate() error check failed, got error: %v", err)
				}
				return
			}

			if err != nil {
				t.Errorf("TodoItemsService.Paginate() unexpected error = %v", err)
				return
			}

			if got == nil {
				t.Errorf("TodoItemsService.Paginate() returned nil list")
				return
			}

			// Check pagination metadata
			if got.Offset != tt.wantList.Offset {
				t.Errorf("TodoItemsService.Paginate() Offset = %v, want %v", got.Offset, tt.wantList.Offset)
			}
			if got.Limit != tt.wantList.Limit {
				t.Errorf("TodoItemsService.Paginate() Limit = %v, want %v", got.Limit, tt.wantList.Limit)
			}
			if got.HasMore != tt.wantList.HasMore {
				t.Errorf("TodoItemsService.Paginate() HasMore = %v, want %v", got.HasMore, tt.wantList.HasMore)
			}

			// Check data length
			if len(got.Data) != len(tt.wantList.Data) {
				t.Errorf("TodoItemsService.Paginate() Data length = %v, want %v", len(got.Data), len(tt.wantList.Data))
			}

			// Verify repository was called correctly
			if len(mockRepo.PaginateCalls) != 1 {
				t.Errorf("Expected 1 call to Paginate, got %d", len(mockRepo.PaginateCalls))
				return
			}

			call := mockRepo.PaginateCalls[0]
			if call.Ctx != ctx {
				t.Errorf("Paginate called with wrong context")
			}

			// Check that default values were applied
			expectedFilter := tt.filter
			if expectedFilter.PerPage == 0 {
				expectedFilter.PerPage = 15
			}
			if expectedFilter.Page == 0 {
				expectedFilter.Page = 1
			}

			if call.Filter.PerPage != expectedFilter.PerPage {
				t.Errorf("Paginate called with wrong PerPage: got %v, want %v", call.Filter.PerPage, expectedFilter.PerPage)
			}
			if call.Filter.Page != expectedFilter.Page {
				t.Errorf("Paginate called with wrong Page: got %v, want %v", call.Filter.Page, expectedFilter.Page)
			}
		})
	}
}
