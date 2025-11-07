package domain

import (
	"github.com/google/uuid"
	"time"
)

type AuditAction string

const (
	AuditInsert AuditAction = "INSERT"
	AuditUpdate AuditAction = "UPDATE"
	AuditDelete AuditAction = "DELETE"
)

type ItemHistory struct {
	ID         int64
	ItemID     uuid.UUID
	Action     AuditAction
	ActorID    uuid.UUID
	ActorRole  string
	RecordedAt time.Time
	OldData    map[string]any
	NewData    map[string]any
}
