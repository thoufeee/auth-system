package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/thoufeee/auth-system/models"
	"gorm.io/gorm"
)

type TrainerRepository struct {
	DB *gorm.DB
}

func NewTrainerRepository(db *gorm.DB) *TrainerRepository {
	return &TrainerRepository{
		DB: db,
	}
}

// to get trainer details by id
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
