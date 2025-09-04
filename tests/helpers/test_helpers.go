package helpers

import (
	"context"
	"database/sql"
	"log/slog"
	"time"

	"github.com/milito-78/todolist_challenge/cmd/migration"
	"github.com/milito-78/todolist_challenge/configs"
	"github.com/milito-78/todolist_challenge/domains"
	"github.com/milito-78/todolist_challenge/infrastructure/connections"
	"github.com/milito-78/todolist_challenge/pkg"

	_ "github.com/lib/pq"
)

// TestTodoItem creates a test TodoItem with default values
func TestTodoItem() *domains.TodoItem {
	return &domains.TodoItem{
		Description: "Test todo item",
		DueDate:     time.Date(2024, 12, 31, 23, 59, 59, 0, time.UTC),
	}
}

// TestTodoItemWithID creates a test TodoItem with a specific ID
func TestTodoItemWithID(id string) *domains.TodoItem {
	item := TestTodoItem()
	item.ID = id
	return item
}

// TestTodoItemWithDescription creates a test TodoItem with a specific description
func TestTodoItemWithDescription(description string) *domains.TodoItem {
	item := TestTodoItem()
	item.Description = description
	return item
}

// TestTodoItemWithDueDate creates a test TodoItem with a specific due date
func TestTodoItemWithDueDate(dueDate time.Time) *domains.TodoItem {
	item := TestTodoItem()
	item.DueDate = dueDate
	return item
}

// TestTodoItemComplete creates a test TodoItem with all fields specified
func TestTodoItemComplete(id, description string, dueDate time.Time) *domains.TodoItem {
	return &domains.TodoItem{
		ID:          id,
		Description: description,
		DueDate:     dueDate,
	}
}

// TestTodoItemFilter creates a test TodoItemFilter with default values
func TestTodoItemFilter() domains.TodoItemFilter {
	return domains.TodoItemFilter{
		Page:    1,
		PerPage: 15,
	}
}

// TestTodoItemFilterWithDescription creates a test TodoItemFilter with description
func TestTodoItemFilterWithDescription(description string) domains.TodoItemFilter {
	filter := TestTodoItemFilter()
	filter.Description = description
	return filter
}

// TestTodoItemFilterWithDateRange creates a test TodoItemFilter with date range
func TestTodoItemFilterWithDateRange(from, to time.Time) domains.TodoItemFilter {
	filter := TestTodoItemFilter()
	filter.DueDateFrom = from
	filter.DueDateTo = to
	return filter
}

// TestTodoItemFilterWithPagination creates a test TodoItemFilter with pagination
func TestTodoItemFilterWithPagination(page, perPage uint64) domains.TodoItemFilter {
	filter := TestTodoItemFilter()
	filter.Page = page
	filter.PerPage = perPage
	return filter
}

// TestContext creates a test context with logger
func TestContext(config configs.Config) context.Context {
	return pkg.ContextWithLogger(context.Background(), pkg.NewLogger(config.App.ServiceFullName(), config.App.GetLevel()))
}

// TestContextWithTimeout creates a test context with timeout
func TestContextWithTimeout(config configs.Config, timeout time.Duration) (context.Context, context.CancelFunc) {
	ctx := TestContext(config)
	return context.WithTimeout(ctx, timeout)
}

// TestDatabase represents a test database connection and utilities
type TestDatabase struct {
	DB     *sql.DB
	closed bool
}

// NewTestDatabase creates a new test database connection
func NewTestDatabase(ctx context.Context, config configs.Config) (*TestDatabase, error) {
	logger := pkg.GetLoggerFromContext(ctx)
	db, err := connections.NewPostgresConnection(ctx, config.Postgres)
	if err != nil {
		return nil, err
	}

	// Test the connection
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	testDB := &TestDatabase{DB: db}

	// Initialize the database schema
	if err := testDB.initSchema(logger); err != nil {
		db.Close()
		return nil, err
	}

	return testDB, nil
}

// Close closes the test database connection
func (td *TestDatabase) Close() error {
	if td.closed {
		return nil
	}
	td.closed = true
	return td.DB.Close()
}

// Clean removes all data from test tables
func (td *TestDatabase) Clean() error {
	_, err := td.DB.Exec("DELETE FROM todo_items")
	return err
}

// initSchema creates the necessary tables for testing
func (td *TestDatabase) initSchema(logger *slog.Logger) error {
	err := migration.RunMigrations(td.DB, logger, "./../../migrations")
	if err != nil {
		return err
	}
	return nil
}

// SeedTodoItems inserts test todo items into the database
func (td *TestDatabase) SeedTodoItems(items []*domains.TodoItem) error {
	for _, item := range items {
		insertSQL := `
		INSERT INTO todo_items (description, due_date) 
		VALUES ($1, $2) 
		RETURNING id`

		err := td.DB.QueryRow(insertSQL, item.Description, item.DueDate).Scan(&item.ID)
		if err != nil {
			return err
		}
	}
	return nil
}

// GetTodoItemCount returns the number of todo items in the database
func (td *TestDatabase) GetTodoItemCount() (int, error) {
	var count int
	err := td.DB.QueryRow("SELECT COUNT(*) FROM todo_items").Scan(&count)
	return count, err
}

// GetTodoItemByID retrieves a todo item by ID from the database
func (td *TestDatabase) GetTodoItemByID(id string) (*domains.TodoItem, error) {
	item := &domains.TodoItem{}
	err := td.DB.QueryRow(
		"SELECT id, description, due_date FROM todo_items WHERE id = $1",
		id,
	).Scan(&item.ID, &item.Description, &item.DueDate)

	if err != nil {
		return nil, err
	}
	return item, nil
}

// AssertTodoItemsEqual compares two TodoItem instances for equality
func AssertTodoItemsEqual(item1, item2 *domains.TodoItem) bool {
	if item1 == nil && item2 == nil {
		return true
	}
	if item1 == nil || item2 == nil {
		return false
	}

	return item1.ID == item2.ID &&
		item1.Description == item2.Description &&
		item1.DueDate.Equal(item2.DueDate)
}

// AssertTodoItemListsEqual compares two TodoItemList instances for equality
func AssertTodoItemListsEqual(list1, list2 *domains.TodoItemList) bool {
	if list1 == nil && list2 == nil {
		return true
	}
	if list1 == nil || list2 == nil {
		return false
	}

	if len(list1.Data) != len(list2.Data) {
		return false
	}

	for i, item1 := range list1.Data {
		if !AssertTodoItemsEqual(item1, list2.Data[i]) {
			return false
		}
	}

	return list1.Offset == list2.Offset &&
		list1.Limit == list2.Limit &&
		list1.HasMore == list2.HasMore
}

// TimePtr returns a pointer to the given time value
func TimePtr(t time.Time) *time.Time {
	return &t
}

// StringPtr returns a pointer to the given string value
func StringPtr(s string) *string {
	return &s
}

// Int64Ptr returns a pointer to the given int64 value
func Int64Ptr(i int64) *int64 {
	return &i
}

// Float64Ptr returns a pointer to the given float64 value
func Float64Ptr(f float64) *float64 {
	return &f
}

// BoolPtr returns a pointer to the given bool value
func BoolPtr(b bool) *bool {
	return &b
}

// TestTimes provides common test time values
var TestTimes = struct {
	Now       time.Time
	Tomorrow  time.Time
	Yesterday time.Time
	NextWeek  time.Time
	LastWeek  time.Time
}{
	Now:       time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC),
	Tomorrow:  time.Date(2024, 1, 16, 12, 0, 0, 0, time.UTC),
	Yesterday: time.Date(2024, 1, 14, 12, 0, 0, 0, time.UTC),
	NextWeek:  time.Date(2024, 1, 22, 12, 0, 0, 0, time.UTC),
	LastWeek:  time.Date(2024, 1, 8, 12, 0, 0, 0, time.UTC),
}

// TestDescriptions provides common test description values
var TestDescriptions = struct {
	Short   string
	Medium  string
	Long    string
	Empty   string
	Special string
}{
	Short:   "Short task",
	Medium:  "This is a medium length task description",
	Long:    "This is a very long task description that contains a lot of text and should test how the system handles longer descriptions without any issues whatsoever",
	Empty:   "",
	Special: "Task with special chars: !@#$%^&*()_+-=[]{}|;':\",./<>?",
}
