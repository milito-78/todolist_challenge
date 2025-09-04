package requests

type TodoItemFilterRequest struct {
	Description string     `query:"description" `
	DueDateFrom CustomTime `query:"due_date_from"`
	DueDateTo   CustomTime `query:"due_date_to"`
	Page        uint64     `query:"page,omitempty"`
	PerPage     uint64     `query:"per_page,omitempty"`
}

type TodoCreateRequest struct {
	Description string     `json:"description" validate:"required" example:"Complete project documentation"`
	DueDate     CustomTime `json:"due_date" validate:"required" example:"2024-12-31 23:59:59"`
}

type TodoUpdateRequest struct {
	Description string     `json:"description" validate:"required" example:"Updated task description"`
	DueDate     CustomTime `json:"due_date" validate:"required" example:"2024-12-31 23:59:59"`
}
