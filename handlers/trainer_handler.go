package handlers

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/thoufeee/auth-system/dto"
	service "github.com/thoufeee/auth-system/services"
	"github.com/thoufeee/common-system/middleware"
	"github.com/thoufeee/common-system/response"
)

// trainer handler struct >>>

type TrainerHandler struct {
	trainerService *service.TrainerService
}

func NewTrainerHandler(trainerService *service.TrainerService) *TrainerHandler {
	return &TrainerHandler{
		trainerService: trainerService,
	}
}

func (h *TrainerHandler) Register(c *gin.Context) {
	ctx := c.Request.Context()
	logger := middleware.GetLogger(ctx)

	var req dto.TrainerRegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Warn(
			"invalid registration request",
			"error", err,
		)

		c.JSON(response.StatusBadRequest, response.Error(
			response.MsgBadRequest,
			"Please provide valid registration details",
		))
		return
	}

	trainer, err := h.trainerService.Register(ctx, req)
	if err != nil {
		var valErr *dto.ValidationError
		switch {
		case errors.As(err, &valErr):
			c.JSON(response.StatusBadRequest, response.Error(
				response.MsgBadRequest,
				valErr.Message,
			))
		case errors.Is(err, service.ErrUserMailExists):
			c.JSON(response.StatusConflict, response.Error(
				response.MsgConflict,
				service.ErrUserMailExists.Error(),
			))

		case errors.Is(err, service.ErrUserPhoneExists):
			c.JSON(response.StatusConflict, response.Error(
				response.MsgConflict,
				service.ErrUserPhoneExists.Error(),
			))

		default:
			logger.Error(
				"registration handler failed",
				"error", err,
			)

			c.JSON(response.StatusInternalServerError, response.Error(
				response.CodeInternal,
				"Unable to register user",
			))
		}
		return
	}

	c.JSON(response.StatusOK, response.Success(
		response.CodeSuccess,
		"Trainer registration successful. Awaiting approval",
		*trainer,
	))
}
