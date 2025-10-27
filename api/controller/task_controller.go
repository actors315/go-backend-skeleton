package controller

import (
	"net/http"
	"strconv"

	"github.com/actors315/go-backend-skeleton/domain"
	"github.com/actors315/go-backend-skeleton/usecase"
	"github.com/gin-gonic/gin"
)

type TaskController struct {
	taskUseCase usecase.TaskUseCase
}

func NewTaskController(taskUseCase usecase.TaskUseCase) *TaskController {
	return &TaskController{
		taskUseCase: taskUseCase,
	}
}

func (c *TaskController) CreateTask(ctx *gin.Context) {
	var request struct {
		Title       string `json:"title" binding:"required"`
		Description string `json:"description"`
		UserID      uint   `json:"user_id" binding:"required"`
	}
	
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, domain.NewErrorResponse("validation_error", err.Error()))
		return
	}
	
	task, err := c.taskUseCase.CreateTask(request.Title, request.Description, request.UserID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, domain.NewErrorResponse("database_error", err.Error()))
		return
	}
	
	ctx.JSON(http.StatusCreated, domain.NewSuccessResponse("Task created successfully", task))
}

func (c *TaskController) GetTaskByID(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, domain.NewErrorResponse("invalid_id", "Invalid task ID"))
		return
	}
	
	task, err := c.taskUseCase.GetTaskByID(uint(id))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, domain.NewErrorResponse("database_error", err.Error()))
		return
	}
	
	if task == nil {
		ctx.JSON(http.StatusNotFound, domain.NewErrorResponse("not_found", "Task not found"))
		return
	}
	
	ctx.JSON(http.StatusOK, domain.NewSuccessResponse("Task retrieved successfully", task))
}

func (c *TaskController) GetTasksByUserID(ctx *gin.Context) {
	userIDStr := ctx.Param("user_id")
	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, domain.NewErrorResponse("invalid_id", "Invalid user ID"))
		return
	}
	
	tasks, err := c.taskUseCase.GetTasksByUserID(uint(userID))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, domain.NewErrorResponse("database_error", err.Error()))
		return
	}
	
	ctx.JSON(http.StatusOK, domain.NewSuccessResponse("Tasks retrieved successfully", tasks))
}

func (c *TaskController) UpdateTask(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, domain.NewErrorResponse("invalid_id", "Invalid task ID"))
		return
	}
	
	var request struct {
		Title       string `json:"title" binding:"required"`
		Description string `json:"description"`
		Completed   bool   `json:"completed"`
	}
	
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, domain.NewErrorResponse("validation_error", err.Error()))
		return
	}
	
	task, err := c.taskUseCase.UpdateTask(uint(id), request.Title, request.Description, request.Completed)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, domain.NewErrorResponse("database_error", err.Error()))
		return
	}
	
	ctx.JSON(http.StatusOK, domain.NewSuccessResponse("Task updated successfully", task))
}

func (c *TaskController) DeleteTask(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, domain.NewErrorResponse("invalid_id", "Invalid task ID"))
		return
	}
	
	err = c.taskUseCase.DeleteTask(uint(id))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, domain.NewErrorResponse("database_error", err.Error()))
		return
	}
	
	ctx.JSON(http.StatusOK, domain.NewSuccessResponse("Task deleted successfully", nil))
}