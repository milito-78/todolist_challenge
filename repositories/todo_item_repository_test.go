package repositories

import (
	"database/sql"
	"testing"
	"time"

	"github.com/milito-78/todolist_challenge/cmd/migration"
	"github.com/milito-78/todolist_challenge/configs"
	"github.com/milito-78/todolist_challenge/domains"
	"github.com/milito-78/todolist_challenge/infrastructure/connections"
	"github.com/milito-78/todolist_challenge/pkg"

	_ "github.com/lib/pq"
)

// TestTodoItemRepository_Create tests the Create method with an in-memory database
func TestTodoItemRepository_Create(t *testing.T) {
	config := loadEnv()
	ctx := pkg.ContextWithLogger(t.Context(), pkg.NewLogger(config.App.ServiceFullName(), config.App.GetLevel()))
	db := setupInMemoryDB(t, config)
	defer connections.ClosePostgresConnection(ctx, db)

	repo := NewTodoItemRepository(db)
	tests := []struct {
		name    string
		item    *domains.TodoItem
		wantErr bool
		check   func(*testing.T, *domains.TodoItem)
	}{
		{
			name: "successful creation",
			item: &domains.TodoItem{
				Description: "Test todo item",
				DueDate:     time.Date(2024, 12, 31, 23, 59, 59, 0, time.UTC),
			},
			wantErr: false,
			check: func(t *testing.T, created *domains.TodoItem) {
				if created.ID == "" {
					t.Error("Expected ID to be generated, got empty string")
				}
				if created.Description != "Test todo item" {
					t.Errorf("Expected description 'Test todo item', got '%s'", created.Description)
				}
				if !created.DueDate.Equal(time.Date(2024, 12, 31, 23, 59, 59, 0, time.UTC)) {
					t.Errorf("Expected due date to match, got %v", created.DueDate)
				}
			},
		},
		{
			name: "empty description",
			item: &domains.TodoItem{
				Description: "",
				DueDate:     time.Date(2024, 12, 31, 23, 59, 59, 0, time.UTC),
			},
			wantErr: false,
			check: func(t *testing.T, created *domains.TodoItem) {
				if created.ID == "" {
					t.Error("Expected ID to be generated, got empty string")
				}
				if created.Description != "" {
					t.Errorf("Expected empty description, got '%s'", created.Description)
				}
			},
		},
		{
			name: "zero time due date",
			item: &domains.TodoItem{
				Description: "Test with zero time",
				DueDate:     time.Time{},
			},
			wantErr: false,
			check: func(t *testing.T, created *domains.TodoItem) {
				if created.ID == "" {
					t.Error("Expected ID to be generated, got empty string")
				}
				if created.Description != "Test with zero time" {
					t.Errorf("Expected description 'Test with zero time', got '%s'", created.Description)
				}
				if !created.DueDate.IsZero() {
					t.Errorf("Expected zero time, got %v", created.DueDate)
				}
			},
		},
		{
			name: "very long description",
			item: &domains.TodoItem{
				Description: "This is a very long description that should still be handled properly by the database and repository layer without any issues whatsoever",
				DueDate:     time.Date(2024, 12, 31, 23, 59, 59, 0, time.UTC),
			},
			wantErr: false,
			check: func(t *testing.T, created *domains.TodoItem) {
				expectedDesc := "This is a very long description that should still be handled properly by the database and repository layer without any issues whatsoever"
				if created.Description != expectedDesc {
					t.Errorf("Expected long description to be preserved, got '%s'", created.Description)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Execute
			got, err := repo.Create(ctx, tt.item)

			// Assert
			if tt.wantErr {
				if err == nil {
					t.Errorf("TodoItemRepository.Create() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("TodoItemRepository.Create() unexpected error = %v", err)
				return
			}

			if got == nil {
				t.Errorf("TodoItemRepository.Create() returned nil item")
				return
			}

			// Run custom checks
			if tt.check != nil {
				tt.check(t, got)
			}

			// Verify the item was actually stored in the database
			stored, err := repo.Find(ctx, got.ID)
			if err != nil {
				t.Errorf("Failed to find created item: %v", err)
				return
			}

			if stored.ID != got.ID {
				t.Errorf("Stored item ID mismatch: got %v, want %v", stored.ID, got.ID)
			}
			if stored.Description != got.Description {
				t.Errorf("Stored item description mismatch: got %v, want %v", stored.Description, got.Description)
			}
			if !stored.DueDate.Equal(got.DueDate) {
				t.Errorf("Stored item due date mismatch: got %v, want %v", stored.DueDate, got.DueDate)
			}
		})
	}
}

func TestTodoItemRepository_Update(t *testing.T) {
	config := loadEnv()
	ctx := pkg.ContextWithLogger(t.Context(), pkg.NewLogger(config.App.ServiceFullName(), config.App.GetLevel()))
	db := setupInMemoryDB(t, config)
	defer connections.ClosePostgresConnection(ctx, db)

	repo := NewTodoItemRepository(db)
	// First create an item to update
	originalItem := &domains.TodoItem{
		Description: "Original description",
		DueDate:     time.Date(2024, 12, 31, 23, 59, 59, 0, time.UTC),
	}

	created, err := repo.Create(ctx, originalItem)
	if err != nil {
		t.Fatalf("Failed to create item for update test: %v", err)
	}

	tests := []struct {
		name    string
		item    *domains.TodoItem
		wantErr bool
	}{
		{
			name: "successful update",
			item: &domains.TodoItem{
				ID:          created.ID,
				Description: "Updated description",
				DueDate:     time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
			},
			wantErr: false,
		},
		{
			name: "update nonexistent item",
			item: &domains.TodoItem{
				ID:          "nonexistent-id",
				Description: "Should fail",
				DueDate:     time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Execute
			err := repo.Update(ctx, tt.item)

			// Assert
			if tt.wantErr {
				if err == nil {
					t.Errorf("TodoItemRepository.Update() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("TodoItemRepository.Update() unexpected error = %v", err)
				return
			}

			// Verify the item was actually updated in the database
			stored, err := repo.Find(ctx, tt.item.ID)
			if err != nil {
				t.Errorf("Failed to find updated item: %v", err)
				return
			}

			if stored.Description != tt.item.Description {
				t.Errorf("Updated item description mismatch: got %v, want %v", stored.Description, tt.item.Description)
			}
			if !stored.DueDate.Equal(tt.item.DueDate) {
				t.Errorf("Updated item due date mismatch: got %v, want %v", stored.DueDate, tt.item.DueDate)
			}
		})
	}
}

func TestTodoItemRepository_Delete(t *testing.T) {
	config := loadEnv()
	ctx := pkg.ContextWithLogger(t.Context(), pkg.NewLogger(config.App.ServiceFullName(), config.App.GetLevel()))
	db := setupInMemoryDB(t, config)
	defer connections.ClosePostgresConnection(ctx, db)

	repo := NewTodoItemRepository(db)

	// First create an item to delete
	item := &domains.TodoItem{
		Description: "Item to delete",
		DueDate:     time.Date(2024, 12, 31, 23, 59, 59, 0, time.UTC),
	}

	created, err := repo.Create(ctx, item)
	if err != nil {
		t.Fatalf("Failed to create item for delete test: %v", err)
	}

	tests := []struct {
		name    string
		id      string
		wantErr bool
	}{
		{
			name:    "successful delete",
			id:      created.ID,
			wantErr: false,
		},
		{
			name:    "delete nonexistent item",
			id:      "nonexistent-id",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Execute
			err := repo.Delete(ctx, tt.id)

			// Assert
			if tt.wantErr {
				if err == nil {
					t.Errorf("TodoItemRepository.Delete() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("TodoItemRepository.Delete() unexpected error = %v", err)
				return
			}

			// Verify the item was actually deleted from the database
			_, err = repo.Find(ctx, tt.id)
			if err == nil {
				t.Errorf("Expected item to be deleted, but it was found")
			}
		})
	}
}

func TestTodoItemRepository_Find(t *testing.T) {
	config := loadEnv()
	ctx := pkg.ContextWithLogger(t.Context(), pkg.NewLogger(config.App.ServiceFullName(), config.App.GetLevel()))
	db := setupInMemoryDB(t, config)
	defer connections.ClosePostgresConnection(ctx, db)

	repo := NewTodoItemRepository(db)

	// First create an item to find
	item := &domains.TodoItem{
		Description: "Item to find",
		DueDate:     time.Date(2024, 12, 31, 23, 59, 59, 0, time.UTC),
	}

	created, err := repo.Create(ctx, item)
	if err != nil {
		t.Fatalf("Failed to create item for find test: %v", err)
	}

	tests := []struct {
		name     string
		id       string
		wantErr  bool
		wantItem *domains.TodoItem
	}{
		{
			name:    "successful find",
			id:      created.ID,
			wantErr: false,
			wantItem: &domains.TodoItem{
				ID:          created.ID,
				Description: "Item to find",
				DueDate:     time.Date(2024, 12, 31, 23, 59, 59, 0, time.UTC),
			},
		},
		{
			name:    "find nonexistent item",
			id:      "nonexistent-id",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Execute
			got, err := repo.Find(ctx, tt.id)

			// Assert
			if tt.wantErr {
				if err == nil {
					t.Errorf("TodoItemRepository.Find() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("TodoItemRepository.Find() unexpected error = %v", err)
				return
			}

			if got == nil {
				t.Errorf("TodoItemRepository.Find() returned nil item")
				return
			}

			// Check the returned item
			if got.ID != tt.wantItem.ID {
				t.Errorf("TodoItemRepository.Find() ID = %v, want %v", got.ID, tt.wantItem.ID)
			}
			if got.Description != tt.wantItem.Description {
				t.Errorf("TodoItemRepository.Find() Description = %v, want %v", got.Description, tt.wantItem.Description)
			}
			if !got.DueDate.Equal(tt.wantItem.DueDate) {
				t.Errorf("TodoItemRepository.Find() DueDate = %v, want %v", got.DueDate, tt.wantItem.DueDate)
			}
		})
	}
}

func TestTodoItemRepository_Paginate(t *testing.T) {
	config := loadEnv()
	ctx := pkg.ContextWithLogger(t.Context(), pkg.NewLogger(config.App.ServiceFullName(), config.App.GetLevel()))
	db := setupInMemoryDB(t, config)
	defer connections.ClosePostgresConnection(ctx, db)

	repo := NewTodoItemRepository(db)

	// Create test data
	testItems := []*domains.TodoItem{
		{
			Description: "First item",
			DueDate:     time.Date(2024, 12, 31, 23, 59, 59, 0, time.UTC),
		},
		{
			Description: "Second item",
			DueDate:     time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		},
		{
			Description: "Third item",
			DueDate:     time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC),
		},
	}

	for _, item := range testItems {
		_, err := repo.Create(ctx, item)
		if err != nil {
			t.Fatalf("Failed to create test item: %v", err)
		}
	}

	tests := []struct {
		name       string
		filter     domains.TodoItemFilter
		wantErr    bool
		checkCount func(int) bool
	}{
		{
			name: "basic pagination",
			filter: domains.TodoItemFilter{
				Page:    1,
				PerPage: 10,
			},
			wantErr: false,
			checkCount: func(count int) bool {
				return count >= 3 // Should have at least our test items
			},
		},
		{
			name: "pagination with limit",
			filter: domains.TodoItemFilter{
				Page:    1,
				PerPage: 2,
			},
			wantErr: false,
			checkCount: func(count int) bool {
				return count <= 2 // Should be limited to 2 items
			},
		},
		{
			name: "filter by description",
			filter: domains.TodoItemFilter{
				Description: "First",
				Page:        1,
				PerPage:     10,
			},
			wantErr: false,
			checkCount: func(count int) bool {
				return count >= 1 // Should find at least the "First item"
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Execute
			got, err := repo.Paginate(ctx, tt.filter)

			// Assert
			if tt.wantErr {
				if err == nil {
					t.Errorf("TodoItemRepository.Paginate() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("TodoItemRepository.Paginate() unexpected error = %v", err)
				return
			}

			if got == nil {
				t.Errorf("TodoItemRepository.Paginate() returned nil list")
				return
			}

			// Check count
			if tt.checkCount != nil && !tt.checkCount(len(got.Data)) {
				t.Errorf("TodoItemRepository.Paginate() count check failed, got %d items", len(got.Data))
			}

			// Verify pagination metadata
			if got.Offset != tt.filter.Page {
				t.Errorf("TodoItemRepository.Paginate() Offset = %v, want %v", got.Offset, tt.filter.Page)
			}
			if got.Limit != tt.filter.PerPage {
				t.Errorf("TodoItemRepository.Paginate() Limit = %v, want %v", got.Limit, tt.filter.PerPage)
			}
		})
	}
}

func loadEnv() configs.Config {
	return configs.LoadEnvFile("./../.env.test")
}

// setupInMemoryDB creates an in-memory PostgreSQL database for testing
func setupInMemoryDB(t *testing.T, config configs.Config) *sql.DB {
	db, err := connections.NewPostgresConnection(t.Context(), config.Postgres)
	if err != nil {
		t.Skip("Skipping repository tests: no test database available")
		return nil
	}

	logger := pkg.GetLoggerFromContext(t.Context())

	err = migration.RunMigrations(db, logger, "./../migrations")
	if err != nil {
		t.Fatalf("Failed to create test table: %v", err)
		return nil
	}

	// Clean up any existing data
	if _, err := db.Exec("DELETE FROM todo_items"); err != nil {
		t.Fatalf("Failed to clean test table: %v", err)
	}

	return db
}
