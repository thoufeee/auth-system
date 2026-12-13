package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/thoufeee/auth-system/dto"
	"github.com/thoufeee/auth-system/models"
	"github.com/thoufeee/auth-system/repository"
	"github.com/thoufeee/common-system/constants"
	"github.com/thoufeee/common-system/middleware"
	"github.com/thoufeee/common-system/nats"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// trainer registration struct

type TrainerService struct {
	userRepo         *repository.UserRepository
	refreshTokenRepo *repository.RefreshTokenRepository
	tokenService     *TokenService
	outboxService    *OutboxService
}

func NewTrainerService(
	userRepo *repository.UserRepository,
	refreshTokenRepo *repository.RefreshTokenRepository,
	tokenService *TokenService,
	outboxService *OutboxService,
) *TrainerService {
	return &TrainerService{
		userRepo:         userRepo,
		refreshTokenRepo: refreshTokenRepo,
		tokenService:     tokenService,
		outboxService:    outboxService,
	}
}

// trainer register >>>

func (s *TrainerService) Register(
	ctx context.Context,
	req dto.TrainerRegisterRequest,
) (*models.Trainer, error) {

	logger := middleware.GetLogger(ctx)

	if err := dto.ValidateRegistrationInput(req.Email, req.Phone, req.Password); err != nil {
		logger.Warn("trainer registration validation failed", "error", err)
		return nil, err
	}

	// Check email
	_, err := s.userRepo.GetByEmail(ctx, req.Email)

	if err == nil {
		logger.Warn("trainer registration rejected: email already exists")
		return nil, ErrUserMailExists
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		logger.Error("failed to check trainer email", "error", err)
		return nil, err
	}

	// Check phone
	_, err = s.userRepo.GetByPhone(ctx, req.Phone)

	if err == nil {
		logger.Warn("trainer registration rejected: phone already exists")
		return nil, ErrUserPhoneExists
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		logger.Error("failed to check trainer phone", "error", err)
		return nil, err
	}

	logger.Info("trainer email and phone validation successful")

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(req.Password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		logger.Error("failed to hash trainer password", "error", err)
		return nil, err
	}

	// Create user and trainer in one transaction
	var trainer models.Trainer

	err = s.userRepo.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {

		user := models.User{
			ID:           uuid.New(),
			Name:         req.Name,
			Email:        req.Email,
			Phone:        req.Phone,
			Age:          req.Age,
			PasswordHash: string(hashedPassword),
			Role:         constants.RoleTrainer,
			Status:       string(constants.UserActive),
		}

		if err := tx.Create(&user).Error; err != nil {
			logger.Error("failed to create trainer user", "error", err)
			return err
		}

		trainer = models.Trainer{
			ID:              uuid.New(),
			UserID:          user.ID,
			Bio:             req.Bio,
			Specializations: pq.StringArray(req.Specializations),
			Certifications:  pq.StringArray(req.Certifications),
			ExperienceYears: req.ExperienceYears,
			HourlyRate:      req.HourlyRate,
			Status:          constants.StatusPending,
		}

		if err := tx.Create(&trainer).Error; err != nil {
			logger.Error("failed to create trainer profile", "error", err)
			return err
		}

		// Create trainer registration event
		eventPayload := nats.TrainerRegisteredPayload{
			UserID:          user.ID.String(),
			Name:            user.Name,
			Age:             user.Age,
			Phone:           user.Phone,
			Bio:             trainer.Bio,
			Specializations: []string(trainer.Specializations),
			ExperienceYears: trainer.ExperienceYears,
			Certifications:  []string(trainer.Certifications),
			HourlyRate:      trainer.HourlyRate,
		}

		if err := s.outboxService.CreateEvent(
			ctx,
			tx,
			nats.SubjectTrainerRegistered,
			eventPayload,
		); err != nil {
			return fmt.Errorf("failed to create trainer outbox event: %w", err)
		}

		return nil

	})

	if err != nil {
		logger.Error("trainer registration transaction failed", "error", err)
		return nil, err
	}

	logger.Info(
		"trainer registered successfully",
		"user_id", trainer.UserID,
		"trainer_id", trainer.ID,
	)

	return &trainer, nil
}
