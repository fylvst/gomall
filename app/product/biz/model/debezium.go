package model

import (
	"encoding/json"
	"time"
)

type DebeziumMessage struct {
	Payload DebeziumPayload `json:"payload"`
}

type DebeziumPayload struct {
	Before json.RawMessage `json:"before"`
	After  json.RawMessage `json:"after"`
	Op     string          `json:"op"`
	TsMs   int64           `json:"ts_ms"`
}

type ProductOutboxRow struct {
	ID          int64     `json:"id"`
	AggregateID int64     `json:"aggregate_id"`
	EventType   string    `json:"event_type"`
	Payload     string    `json:"payload"` // ⚠️ string，不是 struct
	CreatedAt   time.Time `json:"created_at"`
}

type ProductUpdatedPayload struct {
	ProductID int64 `json:"product_id"`
}
