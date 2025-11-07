package dto

import (
	"github.com/google/uuid"
	"time"
)

type GetItemHistory struct {
	ID         int64     `json:"id"`
	ItemID     uuid.UUID `json:"item_id"`
	Action     string    `json:"action"`
	ActorID    uuid.UUID `json:"actor_id"`
	ActorRole  string    `json:"actor_role"`
	RecordedAt time.Time `json:"recorded_at"`
	OldData    any       `json:"old_data,omitempty"`
	NewData    any       `json:"new_data,omitempty"`
}

type ItemHistoryList struct {
	History []GetItemHistory `json:"history"`
}
