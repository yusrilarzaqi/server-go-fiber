package types

import (
	"time"

	"github.com/google/uuid"
)

type ListBorrowParams struct {
	Page     int    `query:"page" validate:"min=1"`
	PageSize int    `query:"page_size" validate:"min=1,max=100"`
	Search   string `query:"search"`
	SortBy   string `query:"sort_by"`
	Order    string `query:"order_by"`
}

type BorrowStats struct {
	Total    int64 `json:"total"`
	Borrowed int64 `json:"borrowed"`
	Returned int64 `json:"returned"`
}

type BorrowResponse struct {
	ID           uuid.UUID  `json:"id"`
	BorrowedAt   time.Time  `json:"borrowed_at"`
	DueDate      time.Time  `json:"due_date"`
	ReturnedAt   *time.Time `json:"returned_at"`
	OverDueDays  int        `json:"overdue_days"`
	FineAmount   int        `json:"fine_amount"`
	BorrowStatus string     `json:"status"`
	Book         BookMini   `json:"book"`
	User         UserMini   `json:"user"`
}

type UserMini struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	Avatar   string `json:"avatar"`
}

type BookMini struct {
	Title      string `json:"title"`
	Author     string `json:"author"`
	Status     string `json:"status"`
	CoverImage string `json:"cover_image"`
}
