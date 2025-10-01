package model

import (
	"fmt"
	"time"
)

type Subscription struct {
	ID          string    `db:"id" json:"id"`
	ServiceName string    `db:"service_name" json:"service_name"`
	Price       int       `db:"price" json:"price"`
	UserID      string    `db:"user_id" json:"user_id"`
	StartMonth  int       `db:"start_month" json:"start_month"`
	StartYear   int       `db:"start_year" json:"start_year"`
	EndMonth    *int      `db:"end_month" json:"end_month,omitempty"`
	EndYear     *int      `db:"end_year" json:"end_year,omitempty"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time `db:"updated_at" json:"updated_at"`
}

// DTO для запроса на создание
type CreateSubscriptionRequest struct {
	ServiceName string  `json:"service_name" validate:"required,min=2,max=100"`
	Price       int     `json:"price" validate:"required,min=0"`
	UserID      string  `json:"user_id" validate:"required,uuid4"`
	StartDate   string  `json:"start_date" validate:"required,datetime=01-2006"`          // MM-YYYY
	EndDate     *string `json:"end_date,omitempty" validate:"omitempty,datetime=01-2006"` // MM-YYYY
}

// Помощник для разбора ММ-ГГГГ на месяц/год
func ParseMonthYear(s string) (int, int, error) {
	var m, y int
	_, err := fmt.Sscanf(s, "%02d-%04d", &m, &y)
	if err != nil {
		// try without leading zero
		_, err = fmt.Sscanf(s, "%d-%d", &m, &y)
		if err != nil {
			return 0, 0, err
		}
	}
	return m, y, nil
}
