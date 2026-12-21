package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	service "github.com/thoufeee/auth-system/services"
)

// internal trainer model
type InternalTrainerHandler struct {
	trainerService *service.TrainerService
}

func NewInternalTrainerHandler(
	trainerService *service.TrainerService,
) *InternalTrainerHandler {
	return &InternalTrainerHandler{
		trainerService: trainerService,
	}
}

// GET pending trainers
func (h *InternalTrainerHandler) ListPendingTrainers(c *gin.Context) {
	limit := 20
	offset := 0

	trainers, total, err := h.trainerService.ListPendingTrainers(
		c.Request.Context(),
		limit,
		offset,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to retrieve pending trainers",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"trainers": trainers,
			"total":    total,
			"limit":    limit,
			"offset":   offset,
		},
	})
}

// approval trainers
func (h *InternalTrainerHandler) ApproveTrainer(c *gin.Context) {
	trainerID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid trainer ID",
		})
		return
	}

	err = h.trainerService.ApproveTrainer(
		c.Request.Context(),
		trainerID,
	)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Trainer approved successfully",
	})
}

// reject trainers
func (h *InternalTrainerHandler) RejectTrainer(c *gin.Context) {
	trainerID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid trainer ID",
		})
		return
	}

	err = h.trainerService.RejectTrainer(
		c.Request.Context(),
		trainerID,
	)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Trainer rejected successfully",
	})
}
