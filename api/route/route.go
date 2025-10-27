package route

import (
	"github.com/actors315/go-backend-skeleton/bootstrap"
	"github.com/actors315/go-backend-skeleton/repository"
	"github.com/actors315/go-backend-skeleton/usecase"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine, db *bootstrap.Database) {
	// Initialize repositories
	userRepo := repository.NewUserRepository(db.DB)
	taskRepo := repository.NewTaskRepository(db.DB)
	
	// Initialize use cases
	userUseCase := usecase.NewUserUseCase(userRepo)
	taskUseCase := usecase.NewTaskUseCase(taskRepo)
	
	// Setup routes
	SetupUserRoutes(router, userUseCase)
	SetupTaskRoutes(router, taskUseCase)
	
	// Health check route
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "OK",
			"message": "Server is running",
		})
	})
}