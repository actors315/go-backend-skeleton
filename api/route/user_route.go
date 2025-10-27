package route

import (
	"github.com/actors315/go-backend-skeleton/api/controller"
	"github.com/actors315/go-backend-skeleton/usecase"
	"github.com/gin-gonic/gin"
)

func SetupUserRoutes(router *gin.Engine, userUseCase usecase.UserUseCase) {
	userController := controller.NewUserController(userUseCase)
	
	userRoutes := router.Group("/api/users")
	{
		userRoutes.POST("/", userController.CreateUser)
		userRoutes.GET("/:id", userController.GetUserByID)
		userRoutes.PUT("/:id", userController.UpdateUser)
		userRoutes.DELETE("/:id", userController.DeleteUser)
	}
}