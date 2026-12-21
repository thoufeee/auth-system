package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/thoufeee/auth-system/handlers"
	"github.com/thoufeee/common-system/constants"
	"github.com/thoufeee/common-system/middleware"
)

func SetupAuthRoutes(
	router *gin.Engine,
	authHandler *handlers.AuthHandler,
	trainerHandler *handlers.TrainerHandler,
	internalHandler *handlers.InternalTrainerHandler,
	jwtSecret string,
) {
	// API version 1
	api := router.Group("/v1")

	// Authentication routes (open routes)
	auth := api.Group("/user")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
		auth.POST("/refresh", authHandler.Refresh)
	}

	// trainer routes
	trainer := api.Group("/trainer")
	{
		trainer.POST("/register", trainerHandler.Register)
	}

	// protected routes
	protected := api.Group("/user")
	protected.Use(middleware.Authentication(jwtSecret))

	{
		protected.POST("/logout", authHandler.Logout)
		protected.POST("/logout/all", authHandler.LogoutAll)
	}

	internal := router.Group("/internal")
	internal.Use(
		middleware.Authentication(jwtSecret),
		middleware.RequireRoles(constants.RoleAdmin),
	)

	trainers := internal.Group("/trainers")
	{
		trainers.GET("/pending", internalHandler.ListPendingTrainers)
		trainers.PUT("/:id/approve", internalHandler.ApproveTrainer)
		trainers.PUT("/:id/reject", internalHandler.RejectTrainer)
	}
}
