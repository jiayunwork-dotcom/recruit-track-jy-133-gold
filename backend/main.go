package main

import (
	"log"

	"recruit-track/config"
	"recruit-track/handlers"
	"recruit-track/middleware"
	"recruit-track/models"

	"github.com/gin-gonic/gin"
)

func main() {
	config.InitDB()

	config.DB.AutoMigrate(
		&models.Position{},
		&models.PositionChangeLog{},
		&models.Candidate{},
		&models.CandidateTag{},
		&models.CandidatePosition{},
		&models.StageHistory{},
		&models.Interview{},
		&models.Evaluation{},
		&models.Offer{},
		&models.Notification{},
		&models.User{},
	)

	if err := handlers.InitAdminUser(); err != nil {
		log.Printf("Warning: Failed to init admin user: %v", err)
	} else {
		log.Println("Admin user initialized successfully")
	}

	r := gin.Default()
	r.Use(middleware.CORS())

	api := r.Group("/api")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/login", handlers.Login)
			auth.POST("/register", middleware.AuthMiddleware(), handlers.Register)
			auth.GET("/me", middleware.AuthMiddleware(), handlers.GetCurrentUser)
			auth.GET("/users", middleware.AuthMiddleware(), middleware.RequireRole(models.RoleHR), handlers.GetUsers)
			auth.PUT("/users/:id", middleware.AuthMiddleware(), middleware.RequireRole(models.RoleHR), handlers.UpdateUser)
			auth.POST("/users/:id/reset-password", middleware.AuthMiddleware(), middleware.RequireRole(models.RoleHR), handlers.ResetPassword)
			auth.GET("/profile", middleware.AuthMiddleware(), handlers.GetProfile)
			auth.POST("/profile/change-password", middleware.AuthMiddleware(), handlers.ChangePassword)
		}

		api.Use(middleware.AuthMiddleware())

		positions := api.Group("/positions")
		{
			positions.GET("", handlers.GetPositions)
			positions.GET("/:id", handlers.GetPosition)
			positions.POST("", middleware.RequireRole(models.RoleHR), handlers.CreatePosition)
			positions.PUT("/:id", middleware.RequireRole(models.RoleHR), handlers.UpdatePosition)
			positions.PATCH("/:id/status", middleware.RequireRole(models.RoleHR), handlers.UpdatePositionStatus)
			positions.POST("/:id/copy", middleware.RequireRole(models.RoleHR), handlers.CopyPosition)
			positions.DELETE("/:id", middleware.RequireRole(models.RoleHR), handlers.DeletePosition)
			positions.GET("/:id/change-logs", handlers.GetPositionChangeLogs)
			positions.GET("/:id/pipeline-stages", handlers.GetPipelineStages)
			positions.PUT("/:id/pipeline-stages", middleware.RequireRole(models.RoleHR), handlers.UpdatePipelineStages)
		}

		candidates := api.Group("/candidates")
		{
			candidates.GET("", handlers.GetCandidates)
			candidates.GET("/:id", handlers.GetCandidate)
			candidates.GET("/:id/detail", handlers.GetCandidateDetail)
			candidates.POST("", middleware.RequireRole(models.RoleHR), handlers.CreateCandidate)
			candidates.PUT("/:id", middleware.RequireRole(models.RoleHR), handlers.UpdateCandidate)
			candidates.DELETE("/:id", middleware.RequireRole(models.RoleHR), handlers.DeleteCandidate)
			candidates.POST("/:id/associate", middleware.RequireRole(models.RoleHR), handlers.AssociateCandidateToPosition)
			candidates.GET("/:id/positions", handlers.GetCandidatePositions)
			candidates.POST("/import", middleware.RequireRole(models.RoleHR), handlers.ImportCandidates)
			candidates.GET("/tags", handlers.GetCandidateTags)
			candidates.POST("/tags", middleware.RequireRole(models.RoleHR), handlers.CreateCandidateTag)
			candidates.DELETE("/tags/:id", middleware.RequireRole(models.RoleHR), handlers.DeleteCandidateTag)
		}

		pipeline := api.Group("/pipeline")
		{
			pipeline.GET("", handlers.GetCandidatePipeline)
			pipeline.POST("/:id/advance", middleware.RequireRole(models.RoleHR), handlers.AdvanceStage)
			pipeline.GET("/:positionId/board", handlers.GetPipelineBoard)
		}

		interviews := api.Group("/interviews")
		{
			interviews.GET("", handlers.GetInterviews)
			interviews.POST("", middleware.RequireRole(models.RoleHR), handlers.CreateInterview)
			interviews.GET("/:id", handlers.GetInterview)
			interviews.DELETE("/:id", middleware.RequireRole(models.RoleHR), handlers.CancelInterview)
			interviews.POST("/:id/evaluate", handlers.SubmitEvaluation)
			interviews.GET("/:id/evaluations", handlers.GetEvaluations)
		}

		offers := api.Group("/offers")
		{
			offers.GET("", handlers.GetOffers)
			offers.POST("", middleware.RequireRole(models.RoleHR), handlers.CreateOffer)
			offers.POST("/:id/approve", handlers.ApproveOffer)
			offers.POST("/:id/resubmit", middleware.RequireRole(models.RoleHR), handlers.ResubmitOffer)
		}

		stats := api.Group("/stats")
		{
			stats.GET("/dashboard", middleware.RequireRole(models.RoleHR, models.RoleManager), handlers.GetDashboardStats)
			stats.GET("/funnel", handlers.GetRecruitmentFunnel)
			stats.GET("/cycle-time", middleware.RequireRole(models.RoleHR, models.RoleManager), handlers.GetAverageCycleTime)
			stats.GET("/source-effectiveness", middleware.RequireRole(models.RoleHR), handlers.GetSourceEffectiveness)
			stats.GET("/interviewer-workload", middleware.RequireRole(models.RoleHR), handlers.GetInterviewerWorkload)
			stats.GET("/urgent-warnings", middleware.RequireRole(models.RoleHR, models.RoleManager), handlers.GetUrgentPositionWarnings)
		}
	}

	log.Println("Server starting on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Failed to start server: ", err)
	}
}
