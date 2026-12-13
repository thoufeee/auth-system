package models

import "time"

// model for events
type OutboxEvent struct {
	ID            uint      `gorm:"primaryKey"`
	EventID       string    `gorm:"type:uuid;uniqueIndex;not null"`
	Subject       string    `gorm:"not null;index"`
	Payload       []byte    `gorm:"type:jsonb;not null"`
	Status        string    `gorm:"not null;default:PENDING;index"`
	Attempts      int       `gorm:"not null;default:0"`
	NextAttemptAt time.Time `gorm:"index"`
	LastError     string    `gorm:"type:text"`
	CreatedAt     time.Time
	PublishedAt   *time.Time
}

// status
const (
	OutboxStatusPending   = "PENDING"
	OutboxStatusPublished = "PUBLISHED"
	OutboxStatusFailed    = "FAILED"
)
