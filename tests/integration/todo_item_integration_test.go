package integration

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/milito-78/todolist_challenge/configs"
	"github.com/milito-78/todolist_challenge/domains"
	"github.com/milito-78/todolist_challenge/repositories"
	"github.com/milito-78/todolist_challenge/services"
	"github.com/milito-78/todolist_challenge/tests/helpers"
)

// TestTodoItemFullFlow tests the complete flow from service to repository to database
func TestTodoItemFullFlow(t *testing.T) {
	config := loadEnv()
	// Setup test database
	testDB, err := helpers.NewTestDatabase(t.Context(), config)
	if err != nil {
		t.Skipf("Skipping integration tests: cannot connect to test database: %v", err)
		return
	}
	defer testDB.Close()

	// Clean the database before test
	if err := testDB.Clean(); err != nil {
		t.Fatalf("Failed to clean test database: %v", err)
	}

	// Setup repository and service
	repo := repositories.NewTodoItemRepository(testDB.DB)
	service := services.NewTodoItemsService(repo)
	ctx := helpers.TestContext(config)

	t.Run("Create TodoItem Full Flow", func(t *testing.T) {
		// Test data
		description := "Integration test todo item"
		dueDate := time.Date(2024, 12, 31, 23, 59, 59, 0, time.UTC)

		// Execute: Create through service
		created, err := service.Create(ctx, description, dueDate)
		if err != nil {
			t.Fatalf("Failed to create todo item: %v", err)
		}

		// Verify: Item was created with correct data
		if created == nil {
			t.Fatal("Created item is nil")
		}
		if created.ID == "" {
			t.Error("Created item has empty ID")
		}
		if created.Description != description {
			t.Errorf("Created item description = %v, want %v", created.Description, description)
		}
		if !created.DueDate.Equal(dueDate) {
			t.Errorf("Created item due date = %v, want %v", created.DueDate, dueDate)
		}

		// Verify: Item exists in database
		dbItem, err := testDB.GetTodoItemByID(created.ID)
		if err != nil {
			t.Fatalf("Failed to get item from database: %v", err)
		}
		if !helpers.AssertTodoItemsEqual(created, dbItem) {
			t.Error("Created item doesn't match database item")
		}

		// Verify: Can find item through service
		found, err := service.Find(ctx, created.ID)
		if err != nil {
			t.Fatalf("Failed to find created item: %v", err)
		}
		if !helpers.AssertTodoItemsEqual(created, found) {
			t.Error("Found item doesn't match created item")
		}

		// Verify: Item appears in pagination
		filter := helpers.TestTodoItemFilter()
		list, err := service.Paginate(ctx, filter)
		if err != nil {
			t.Fatalf("Failed to paginate items: %v", err)
		}
		if len(list.Data) == 0 {
			t.Error("No items found in pagination")
		}

		// Find our created item in the list
		foundItem := false
		for _, item := range list.Data {
			if item.ID == created.ID {
				if !helpers.AssertTodoItemsEqual(created, item) {
					t.Error("Paginated item doesn't match created item")
				}
				foundItem = true
				break
			}
		}
		if !foundItem {
			t.Error("Created item not found in pagination results")
		}
	})

	t.Run("Update TodoItem Full Flow", func(t *testing.T) {
		// Clean database for this test
		if err := testDB.Clean(); err != nil {
			t.Fatalf("Failed to clean test database: %v", err)
		}

		// First create an item
		originalDescription := "Original description"
		originalDueDate := time.Date(2024, 12, 31, 23, 59, 59, 0, time.UTC)

		created, err := service.Create(ctx, originalDescription, originalDueDate)
		if err != nil {
			t.Fatalf("Failed to create todo item for update test: %v", err)
		}

		// Update the item
		updatedDescription := "Updated description"
		updatedDueDate := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)

		updateItem := &domains.TodoItem{
			ID:          created.ID,
			Description: updatedDescription,
			DueDate:     updatedDueDate,
		}

		err = service.Update(ctx, updateItem)
		if err != nil {
			t.Fatalf("Failed to update todo item: %v", err)
		}

		// Verify: Item was updated in database
		dbItem, err := testDB.GetTodoItemByID(created.ID)
		if err != nil {
			t.Fatalf("Failed to get updated item from database: %v", err)
		}
		if dbItem.Description != updatedDescription {
			t.Errorf("Updated item description = %v, want %v", dbItem.Description, updatedDescription)
		}
		if !dbItem.DueDate.Equal(updatedDueDate) {
			t.Errorf("Updated item due date = %v, want %v", dbItem.DueDate, updatedDueDate)
		}

		// Verify: Can find updated item through service
		found, err := service.Find(ctx, created.ID)
		if err != nil {
			t.Fatalf("Failed to find updated item: %v", err)
		}
		if !helpers.AssertTodoItemsEqual(updateItem, found) {
			t.Error("Found item doesn't match updated item")
		}
	})

	t.Run("Delete TodoItem Full Flow", func(t *testing.T) {
		// Clean database for this test
		if err := testDB.Clean(); err != nil {
			t.Fatalf("Failed to clean test database: %v", err)
		}

		// First create an item
		description := "Item to delete"
		dueDate := time.Date(2024, 12, 31, 23, 59, 59, 0, time.UTC)

		created, err := service.Create(ctx, description, dueDate)
		if err != nil {
			t.Fatalf("Failed to create todo item for delete test: %v", err)
		}

		// Verify item exists
		_, err = service.Find(ctx, created.ID)
		if err != nil {
			t.Fatalf("Created item not found before delete: %v", err)
		}

		// Delete the item
		err = service.Delete(ctx, created.ID)
		if err != nil {
			t.Fatalf("Failed to delete todo item: %v", err)
		}

		// Verify: Item no longer exists in database
		_, err = testDB.GetTodoItemByID(created.ID)
		if err == nil {
			t.Error("Item still exists in database after delete")
		}

		// Verify: Cannot find item through service
		_, err = service.Find(ctx, created.ID)
		if err == nil {
			t.Error("Item still found through service after delete")
		}

		// Verify: Database count is correct
		count, err := testDB.GetTodoItemCount()
		if err != nil {
			t.Fatalf("Failed to get item count: %v", err)
		}
		if count != 0 {
			t.Errorf("Expected 0 items in database, got %d", count)
		}
	})

	t.Run("Pagination Full Flow", func(t *testing.T) {
		// Clean database for this test
		if err := testDB.Clean(); err != nil {
			t.Fatalf("Failed to clean test database: %v", err)
		}

		// Create multiple test items
		testItems := []*domains.TodoItem{
			helpers.TestTodoItemWithDescription("First item"),
			helpers.TestTodoItemWithDescription("Second item"),
			helpers.TestTodoItemWithDescription("Third item"),
			helpers.TestTodoItemWithDescription("Fourth item"),
			helpers.TestTodoItemWithDescription("Fifth item"),
		}

		var createdItems []*domains.TodoItem
		for _, item := range testItems {
			created, err := service.Create(ctx, item.Description, item.DueDate)
			if err != nil {
				t.Fatalf("Failed to create test item: %v", err)
			}
			createdItems = append(createdItems, created)
		}

		// Verify we created all items
		if len(createdItems) != len(testItems) {
			t.Fatalf("Expected to create %d items, got %d", len(testItems), len(createdItems))
		}

		// Test pagination with different page sizes
		tests := []struct {
			name     string
			filter   domains.TodoItemFilter
			minItems int
			maxItems int
		}{
			{
				name:     "First page with 3 items",
				filter:   helpers.TestTodoItemFilterWithPagination(1, 3),
				minItems: 3,
				maxItems: 3,
			},
			{
				name:     "Second page with 3 items",
				filter:   helpers.TestTodoItemFilterWithPagination(2, 3),
				minItems: 2,
				maxItems: 3,
			},
			{
				name:     "All items in one page",
				filter:   helpers.TestTodoItemFilterWithPagination(1, 10),
				minItems: 5,
				maxItems: 5,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				list, err := service.Paginate(ctx, tt.filter)
				if err != nil {
					t.Fatalf("Failed to paginate items: %v", err)
				}

				if len(list.Data) < tt.minItems {
					t.Errorf("Expected at least %d items, got %d", tt.minItems, len(list.Data))
				}
				if len(list.Data) > tt.maxItems {
					t.Errorf("Expected at most %d items, got %d", tt.maxItems, len(list.Data))
				}

				// Verify pagination metadata
				if list.Offset != tt.filter.Page {
					t.Errorf("Expected offset %d, got %d", tt.filter.Page, list.Offset)
				}
				if list.Limit != tt.filter.PerPage {
					t.Errorf("Expected limit %d, got %d", tt.filter.PerPage, list.Limit)
				}
			})
		}
	})

	t.Run("Filter by Description Full Flow", func(t *testing.T) {
		// Clean database for this test
		if err := testDB.Clean(); err != nil {
			t.Fatalf("Failed to clean test database: %v", err)
		}

		// Create items with different descriptions
		testItems := []struct {
			description string
			shouldMatch bool
		}{
			{"Important task", true},
			{"Another important item", true},
			{"Regular task", false},
			{"Important meeting", true},
			{"Daily routine", false},
		}

		for _, item := range testItems {
			_, err := service.Create(ctx, item.description, helpers.TestTimes.Tomorrow)
			if err != nil {
				t.Fatalf("Failed to create test item: %v", err)
			}
		}

		// Filter by description containing "important"
		filter := helpers.TestTodoItemFilterWithDescription("important")
		list, err := service.Paginate(ctx, filter)
		if err != nil {
			t.Fatalf("Failed to filter items: %v", err)
		}

		// Count expected matches
		expectedMatches := 0
		for _, item := range testItems {
			if item.shouldMatch {
				expectedMatches++
			}
		}

		if len(list.Data) < expectedMatches {
			t.Errorf("Expected at least %d matching items, got %d", expectedMatches, len(list.Data))
		}

		// Verify all returned items contain the filter term
		for _, item := range list.Data {
			if !containsIgnoreCase(item.Description, "important") {
				t.Errorf("Item description '%s' doesn't contain filter term 'important'", item.Description)
			}
		}
	})
}

// TestTodoItemConcurrency tests concurrent operations on TodoItems
func TestTodoItemConcurrency(t *testing.T) {
	config := loadEnv()
	// Setup test database
	testDB, err := helpers.NewTestDatabase(t.Context(), config)
	if err != nil {
		t.Skipf("Skipping concurrency tests: cannot connect to test database: %v", err)
		return
	}
	defer testDB.Close()

	// Clean the database before test
	if err := testDB.Clean(); err != nil {
		t.Fatalf("Failed to clean test database: %v", err)
	}

	// Setup repository and service
	repo := repositories.NewTodoItemRepository(testDB.DB)
	service := services.NewTodoItemsService(repo)
	ctx := helpers.TestContext(config)

	t.Run("Concurrent Creates", func(t *testing.T) {
		// Clean database for this test
		if err := testDB.Clean(); err != nil {
			t.Fatalf("Failed to clean test database: %v", err)
		}

		const numGoroutines = 10
		results := make(chan *domains.TodoItem, numGoroutines)
		errors := make(chan error, numGoroutines)

		// Start concurrent creates
		for i := 0; i < numGoroutines; i++ {
			go func(id int) {
				description := fmt.Sprintf("Concurrent item %d", id)
				dueDate := helpers.TestTimes.Tomorrow

				created, err := service.Create(ctx, description, dueDate)
				if err != nil {
					errors <- err
					return
				}
				results <- created
			}(i)
		}

		// Collect results
		var createdItems []*domains.TodoItem
		for i := 0; i < numGoroutines; i++ {
			select {
			case item := <-results:
				createdItems = append(createdItems, item)
			case err := <-errors:
				t.Errorf("Concurrent create failed: %v", err)
			case <-time.After(5 * time.Second):
				t.Fatal("Timeout waiting for concurrent creates")
			}
		}

		// Verify all items were created
		if len(createdItems) != numGoroutines {
			t.Errorf("Expected %d created items, got %d", numGoroutines, len(createdItems))
		}

		// Verify all items have unique IDs
		idMap := make(map[string]bool)
		for _, item := range createdItems {
			if idMap[item.ID] {
				t.Errorf("Duplicate ID found: %s", item.ID)
			}
			idMap[item.ID] = true
		}

		// Verify database count
		count, err := testDB.GetTodoItemCount()
		if err != nil {
			t.Fatalf("Failed to get item count: %v", err)
		}
		if count != numGoroutines {
			t.Errorf("Expected %d items in database, got %d", numGoroutines, count)
		}
	})
}

// TestTodoItemErrorHandling tests error scenarios
func TestTodoItemErrorHandling(t *testing.T) {
	config := loadEnv()
	// Setup test database
	testDB, err := helpers.NewTestDatabase(t.Context(), config)
	if err != nil {
		t.Skipf("Skipping error handling tests: cannot connect to test database: %v", err)
		return
	}
	defer testDB.Close()

	// Setup repository and service
	repo := repositories.NewTodoItemRepository(testDB.DB)
	service := services.NewTodoItemsService(repo)
	ctx := helpers.TestContext(config)

	t.Run("Find Non-existent Item", func(t *testing.T) {
		_, err := service.Find(ctx, "non-existent-id")
		if err == nil {
			t.Error("Expected error when finding non-existent item, got nil")
		}
	})

	t.Run("Update Non-existent Item", func(t *testing.T) {
		item := helpers.TestTodoItemWithID("non-existent-id")
		err := service.Update(ctx, item)
		if err == nil {
			t.Error("Expected error when updating non-existent item, got nil")
		}
	})

	t.Run("Delete Non-existent Item", func(t *testing.T) {
		err := service.Delete(ctx, "non-existent-id")
		if err == nil {
			t.Error("Expected error when deleting non-existent item, got nil")
		}
	})

	t.Run("Context Cancellation", func(t *testing.T) {
		// Create a context that's already cancelled
		cancelledCtx, cancel := context.WithCancel(ctx)
		cancel()

		_, err := service.Create(cancelledCtx, "Test item", helpers.TestTimes.Tomorrow)
		if err == nil {
			t.Error("Expected error when using cancelled context, got nil")
		}
	})

	t.Run("Context Timeout", func(t *testing.T) {
		// Create a context with very short timeout
		timeoutCtx, cancel := context.WithTimeout(ctx, 1*time.Nanosecond)
		defer cancel()

		// Wait a bit to ensure timeout
		time.Sleep(1 * time.Millisecond)

		_, err := service.Create(timeoutCtx, "Test item", helpers.TestTimes.Tomorrow)
		if err == nil {
			t.Error("Expected timeout error, got nil")
		}
	})
}

// Helper function to check if a string contains another string (case-insensitive)
func containsIgnoreCase(s, substr string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(substr))
}

func loadEnv() configs.Config {
	return configs.LoadEnvFile("./../../.env.test")
}
