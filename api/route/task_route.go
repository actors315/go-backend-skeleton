package route

import (
	"github.com/actors315/go-backend-skeleton/api/controller"
	"github.com/actors315/go-backend-skeleton/usecase"
	"github.com/gin-gonic/gin"
)

func SetupTaskRoutes(router *gin.Engine, taskUseCase usecase.TaskUseCase) {
	taskController := controller.NewTaskController(taskUseCase)
	
	taskRoutes := router.Group("/api/tasks")
	{
		taskRoutes.POST("/", taskController.CreateTask)
		taskRoutes.GET("/:id", taskController.GetTaskByID)
		taskRoutes.GET("/user/:user_id", taskController.GetTasksByUserID)
		taskRoutes.PUT("/:id", taskController.UpdateTask)
		taskRoutes.DELETE("/:id", taskController.DeleteTask)
	}
}