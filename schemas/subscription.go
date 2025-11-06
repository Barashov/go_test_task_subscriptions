package schemas

import "time"

type Subscription struct {
	ID          string     `json:"id"`
	ServiceName string     `json:"service_name"`
	Price       int        `json:"price"`
	UserID      string     `json:"user_id"`
	StartDate   time.Time  `json:"start_date"`
	EndDate     *time.Time `json:"end_date,omitempty"`
}

type CreateSubscriptionRequest struct {
	ServiceName string  `json:"service_name" validate:"required"`
	Price       int     `json:"price" validate:"gte=0"`
	UserID      string  `json:"user_id" validate:"uuid4"`
	StartDate   string  `json:"start_date" validate:"required"` // формат "MM-YYYY"
	EndDate     *string `json:"end_date,omitempty"`
}
