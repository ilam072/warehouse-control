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

type ItemDiffField struct {
	From any `json:"from"`
	To   any `json:"to"`
}

type ItemDiff struct {
	HistoryID1 int                      `json:"history_id_1"`
	HistoryID2 int                      `json:"history_id_2"`
	Diff       map[string]ItemDiffField `json:"diff"`
}
