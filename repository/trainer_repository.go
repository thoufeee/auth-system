package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/thoufeee/auth-system/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrTrainerNotFound   = errors.New("trainer not found")
	ErrTrainerNotPending = errors.New("trainer is not pending approval")
)

// trainer repo model
type TrainerRepository struct {
	DB *gorm.DB
}

func NewTrainerRepository(db *gorm.DB) *TrainerRepository {
	return &TrainerRepository{
		DB: db,
	}
}

// Get trainer details by user ID
func (r *TrainerRepository) GetByUserID(
	ctx context.Context,
	userID uuid.UUID,
) (*models.Trainer, error) {
	var trainer models.Trainer

	err := r.DB.WithContext(ctx).
		Where("user_id = ?", userID).
		First(&trainer).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, err
	}

	return &trainer, nil
}

// List trainers waiting for admin approval
func (r *TrainerRepository) ListPending(
	ctx context.Context,
	limit int,
	offset int,
) ([]models.Trainer, int64, error) {

	if limit <= 0 || limit > 100 {
		limit = 20
	}

	if offset < 0 {
		offset = 0
	}

	query := r.DB.WithContext(ctx).
		Model(&models.Trainer{}).
		Where("status = ?", "PENDING")

	var total int64

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count pending trainers: %w", err)
	}

	var trainers []models.Trainer

	err := query.
		Preload("User").
		Order("created_at ASC").
		Limit(limit).
		Offset(offset).
		Find(&trainers).Error

	if err != nil {
		return nil, 0, fmt.Errorf("failed to fetch pending trainers: %w", err)
	}

	return trainers, total, nil
}

// Update trainer status only when the current status is PENDING
func (r *TrainerRepository) UpdateStatus(
	ctx context.Context,
	trainerID uuid.UUID,
	newStatus string,
) error {
	if newStatus != "APPROVED" && newStatus != "REJECTED" {
		return fmt.Errorf("invalid trainer status: %s", newStatus)
	}

	result := r.DB.WithContext(ctx).
		Model(&models.Trainer{}).
		Where("id = ? AND status = ?", trainerID, "PENDING").
		Updates(map[string]interface{}{
			"status":     newStatus,
			"updated_at": time.Now().UTC(),
		})

	if result.Error != nil {
		return fmt.Errorf("failed to update trainer status: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		var trainer models.Trainer

		err := r.DB.WithContext(ctx).
			Select("id", "status").
			Where("id = ?", trainerID).
			First(&trainer).Error

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrTrainerNotFound
		}

		if err != nil {
			return fmt.Errorf("failed to check trainer status: %w", err)
		}

		return ErrTrainerNotPending
	}

	return nil
}

// update status for transaction
func (r *TrainerRepository) UpdateStatusTx(
	ctx context.Context,
	tx *gorm.DB,
	trainerID uuid.UUID,
	newStatus string,
) error {
	if tx == nil {
		return fmt.Errorf("database transaction is required")
	}

	if newStatus != "APPROVED" && newStatus != "REJECTED" {
		return fmt.Errorf("invalid trainer status: %s", newStatus)
	}

	result := tx.WithContext(ctx).
		Model(&models.Trainer{}).
		Where(
			"id = ? AND status = ?",
			trainerID,
			"PENDING",
		).
		Updates(map[string]interface{}{
			"status":     newStatus,
			"updated_at": time.Now().UTC(),
		})

	if result.Error != nil {
		return fmt.Errorf("failed to update trainer status: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		var trainer models.Trainer

		err := tx.WithContext(ctx).
			Select("id", "status").
			Where("id = ?", trainerID).
			First(&trainer).Error

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrTrainerNotFound
		}

		if err != nil {
			return fmt.Errorf("failed to check trainer status: %w", err)
		}

		return ErrTrainerNotPending
	}

	return nil
}

// transaction aware trainer lookup

func (r *TrainerRepository) GetByIDTx(
	ctx context.Context,
	tx *gorm.DB,
	trainerID uuid.UUID,
) (*models.Trainer, error) {
	if tx == nil {
		return nil, fmt.Errorf("database transaction is required")
	}

	var trainer models.Trainer

	err := tx.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Preload("User").
		Where("id = ?", trainerID).
		First(&trainer).Error

	if err != nil {
		return nil, err
	}

	return &trainer, nil
}
