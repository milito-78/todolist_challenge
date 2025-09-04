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
	DueDateFrom time.Time
	DueDateTo   time.Time
	Page        uint64
	PerPage     uint64
}
