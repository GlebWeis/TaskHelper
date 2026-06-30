package domain

import (
	"encoding/json"
	"time"
)

type TaskStatus string

const (
	StatusPending    TaskStatus = "pending"
	StatusProcessing TaskStatus = "processing"
	StatusDone       TaskStatus = "done"
	StatusFailed     TaskStatus = "failed"
)

type Task struct {
	ID          string          `db:"id"           json:"id"`
	Title       string          `db:"title"        json:"title"`
	Payload     json.RawMessage `db:"payload"      json:"payload,omitempty"`
	Status      TaskStatus      `db:"status"       json:"status"`
	RetryCount  int             `db:"retry_count"  json:"retry_count"`
	CreatedBy   *string         `db:"created_by"   json:"created_by,omitempty"`
	CreatedAt   time.Time       `db:"created_at"   json:"created_at"`
	UpdatedAt   time.Time       `db:"updated_at"   json:"updated_at"`
	StartedAt   *time.Time      `db:"started_at"   json:"started_at,omitempty"`
	CompletedAt *time.Time      `db:"completed_at" json:"completed_at,omitempty"`
}

type TaskMessage struct {
	TaskID string `json:"task_id"`
}
