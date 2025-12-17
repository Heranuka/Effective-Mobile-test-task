package domain

import (
	"time"
)

type Subscription struct {
	ID          int        `db:"id" json:"id"`
	ServiceName string     `db:"service_name" json:"service_name"`
	Price       int        `db:"price" json:"price"`
	UserID      string     `db:"user_id" json:"user_id"`
	StartDate   time.Time  `db:"start_date" json:"start_date"`
	EndDate     *time.Time `db:"end_date" json:"end_date,omitempty"`
	CreatedAt   time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time  `db:"updated_at" json:"updated_at"`
}

type ListFilter struct {
	UserID      *string
	ServiceName *string
	Limit       int
	Offset      int
}

type SumFilter struct {
	UserID      *string
	ServiceName *string
	From        time.Time
	To          time.Time
}

type SumResponse struct {
	Total int `json:"total"`
}

// ParseMonthYear конвертирует "07-2025" в time.Time (2025-07-01)
func ParseMonthYear(m string) (time.Time, error) {
	return time.Parse("01-2006", m)
}
