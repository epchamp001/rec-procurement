package domain

import (
	"encoding/json"
	"time"
)

type AuditLog struct {
	ID           int64
	ActorUserID  *int64
	Action       string
	EntityType   string
	EntityID     string
	Meta         json.RawMessage
	CreatedAt    time.Time
}
