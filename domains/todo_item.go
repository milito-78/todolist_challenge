package domains

import "time"

type TodoItem struct {
	ID          string
	Description string
	DueDate     time.Time
}

type TodoItemList struct {
	Data []*TodoItem
	Paginate
}

type TodoItemFilter struct {
	Description string
	DueDateFrom string
	DueDateAt   string
	Page        uint64
	PerPage     uint64
}
