package domain

import (
	"github.com/google/uuid"
	"time"
)

type Item struct {
	ID          uuid.UUID
	Sku         string
	Title       string
	Description string
	Quantity    int
	CreatedBy   uuid.UUID
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
