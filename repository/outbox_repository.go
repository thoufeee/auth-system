package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/thoufeee/auth-system/models"
	"gorm.io/gorm"
)

// outbox repo  model
type OutboxRepository struct {
	DB *gorm.DB
}

func NewOutboxRepository(db *gorm.DB) *OutboxRepository {
	return &OutboxRepository{
		DB: db,
	}
}

// repository for outbox creation
func (r *OutboxRepository) Create(
	ctx context.Context,
	tx *gorm.DB,
	event *models.OutboxEvent,
) error {
	if tx == nil {
		return gorm.ErrInvalidTransaction
	}

	return tx.WithContext(ctx).Create(event).Error
}

func (r *OutboxRepository) GetPending(
	ctx context.Context,
	limit int,
) ([]models.OutboxEvent, error) {
	if r.DB == nil {
		return nil, fmt.Errorf("database connection is required")
	}

	if limit <= 0 {
		limit = 10
	}

	var events []models.OutboxEvent

	err := r.DB.WithContext(ctx).
		Where(
			"status = ? AND next_attempt_at <= ?",
			"PENDING",
			time.Now().UTC(),
		).
		Order("created_at ASC").
		Limit(limit).
		Find(&events).Error

	if err != nil {
		return nil, fmt.Errorf("failed to retrieve pending events: %w", err)
	}

	return events, nil
}

// repository for  outbox marking publish
func (r *OutboxRepository) MarkPublished(
	ctx context.Context,
	id uint,
) error {
	now := time.Now().UTC()

	return r.DB.WithContext(ctx).
		Model(&models.OutboxEvent{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"status":       "PUBLISHED",
			"published_at": now,
			"last_error":   "",
		}).Error
}

// repository for  outbox marking failed publish
func (r *OutboxRepository) MarkFailed(
	ctx context.Context,
	id uint,
	message string,
	maxAttempts int,
	retryDelay time.Duration,
) error {
	var event models.OutboxEvent

	err := r.DB.WithContext(ctx).First(&event, id).Error
	if err != nil {
		return err
	}

	attempts := event.Attempts + 1

	status := "PENDING"
	var nextAttempt time.Time

	if attempts >= maxAttempts {
		status = "FAILED"
	} else {
		nextAttempt = time.Now().UTC().Add(retryDelay)
	}

	return r.DB.WithContext(ctx).
		Model(&models.OutboxEvent{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"attempts":        attempts,
			"status":          status,
			"last_error":      message,
			"next_attempt_at": nextAttempt,
		}).Error
}
