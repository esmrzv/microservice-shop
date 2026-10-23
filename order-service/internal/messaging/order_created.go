package messaging

import (
	"time"

	"github.com/google/uuid"
)



type OrderCreatedEvent struct {
	OrderID    uuid.UUID       `json:"order_id"`
	UserID     uuid.UUID       `json:"user_id"`
	Status     string          `json:"status"`
	TotalPrice float64         `json:"total_price"`
	CreatedAt  time.Time       `json:"created_at"`
	Items      []OrderItemData `json:"items"`
}


type OrderItemData struct{
	ProductID uuid.UUID         `json:"product_id"`
	Quantity int 				`json:"quantity"`
	Price float64 				`json:"price"`
}	