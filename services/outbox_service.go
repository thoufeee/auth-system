package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/thoufeee/auth-system/models"
	"github.com/thoufeee/auth-system/repository"
	"github.com/thoufeee/common-system/nats"
	"gorm.io/gorm"
)

// outbox service model
type OutboxService struct {
	repo *repository.OutboxRepository
}

// to create outbox  service
func NewOutboxService(repo *repository.OutboxRepository) *OutboxService {
	return &OutboxService{
		repo: repo,
	}
}

// to create the outbox event
func (s *OutboxService) CreateEvent(
	ctx context.Context,
	tx *gorm.DB,
	subject string,
	payload any,
) error {
	if tx == nil {
		return fmt.Errorf("database transaction is required")
	}

	if subject == "" {
		return fmt.Errorf("event subject is required")
	}

	if payload == nil {
		return fmt.Errorf("event payload is required")
	}

	event := nats.Event{
		ID:         uuid.NewString(),
		Type:       subject,
		Version:    1,
		Source:     "auth-service",
		OccurredAt: time.Now().UTC(),
		Payload:    payload,
	}

	if err := event.Validate(); err != nil {
		return fmt.Errorf("invalid outbox event: %w", err)
	}

	eventPayload, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal outbox event: %w", err)
	}

	outboxEvent := models.OutboxEvent{
		EventID: event.ID,
		Subject: subject,
		Payload: eventPayload,
		Status:  models.OutboxStatusPending,
	}

	if err := s.repo.Create(ctx, tx, &outboxEvent); err != nil {
		return fmt.Errorf("failed to save outbox event: %w", err)
	}

	return nil
}

// outbox  worker model
type OutboxWorker struct {
	repo         *repository.OutboxRepository
	natsClient   *nats.Client
	logger       *slog.Logger
	batchSize    int
	pollInterval time.Duration
	maxAttempts  int
	retryDelay   time.Duration
}

// creating new outbox worker
func NewOutboxWorker(
	repo *repository.OutboxRepository,
	natsClient *nats.Client,
	logger *slog.Logger,
) *OutboxWorker {
	return &OutboxWorker{
		repo:         repo,
		natsClient:   natsClient,
		logger:       logger,
		batchSize:    10,
		pollInterval: 3 * time.Second,
		maxAttempts:  10,
		retryDelay:   5 * time.Second,
	}
}

// to run  the worker
func (w *OutboxWorker) Run(ctx context.Context) {
	w.logger.Info("outbox worker started")

	ticker := time.NewTicker(w.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			w.logger.Info("outbox worker stopped")
			return

		case <-ticker.C:
			if err := w.ProcessBatch(ctx); err != nil {
				w.logger.Error(
					"outbox batch processing failed",
					"error", err,
				)
			}
		}
	}
}

// to proccess the worker
func (w *OutboxWorker) ProcessBatch(ctx context.Context) error {
	events, err := w.repo.GetPending(ctx, w.batchSize)
	if err != nil {
		return err
	}

	for _, outboxEvent := range events {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		var event nats.Event

		if err := json.Unmarshal(outboxEvent.Payload, &event); err != nil {
			w.logger.Error(
				"failed to decode outbox event",
				"event_id", outboxEvent.EventID,
				"error", err,
			)

			if updateErr := w.repo.MarkFailed(
				ctx,
				outboxEvent.ID,
				err.Error(),
				w.maxAttempts,
				w.retryDelay,
			); updateErr != nil {
				w.logger.Error("failed to update outbox event", "error", updateErr)
			}

			continue
		}

		if event.ID != outboxEvent.EventID ||
			event.Type != outboxEvent.Subject {
			w.logger.Error(
				"outbox event metadata mismatch",
				"event_id", outboxEvent.EventID,
			)

			if updateErr := w.repo.MarkFailed(
				ctx,
				outboxEvent.ID,
				"outbox event metadata mismatch",
				w.maxAttempts,
				w.retryDelay,
			); updateErr != nil {
				w.logger.Error("failed to update outbox event", "error", updateErr)
			}

			continue
		}

		if err := w.natsClient.PublishEvent(event); err != nil {
			w.logger.Error(
				"NATS event publication failed",
				"event_id", event.ID,
				"subject", event.Type,
				"error", err,
			)

			if updateErr := w.repo.MarkFailed(
				ctx,
				outboxEvent.ID,
				err.Error(),
				w.maxAttempts,
				w.retryDelay,
			); updateErr != nil {
				w.logger.Error("failed to update outbox event", "error", updateErr)
			}

			continue
		}

		if err := w.repo.MarkPublished(ctx, outboxEvent.ID); err != nil {
			w.logger.Error(
				"event published but database status update failed",
				"event_id", event.ID,
				"error", err,
			)
			continue
		}

		w.logger.Info(
			"outbox event published successfully",
			"event_id", event.ID,
			"subject", event.Type,
		)
	}

	return nil
}
