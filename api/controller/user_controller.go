package controller

import (
	"net/http"
	"strconv"

	"github.com/actors315/go-backend-skeleton/domain"
	"github.com/actors315/go-backend-skeleton/usecase"
	"github.com/gin-gonic/gin"
)

type UserController struct {
	userUseCase usecase.UserUseCase
}

func NewUserController(userUseCase usecase.UserUseCase) *UserController {
	return &UserController{
		userUseCase: userUseCase,
	}
}

func (c *UserController) CreateUser(ctx *gin.Context) {
	var request struct {
		Name     string `json:"name" binding:"required"`
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required,min=6"`
	}
	
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, domain.NewErrorResponse("validation_error", err.Error()))
		return
	}
	
	user, err := c.userUseCase.CreateUser(request.Name, request.Email, request.Password)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, domain.NewErrorResponse("database_error", err.Error()))
		return
	}
	
	ctx.JSON(http.StatusCreated, domain.NewSuccessResponse("User created successfully", user))
}

func (c *UserController) GetUserByID(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, domain.NewErrorResponse("invalid_id", "Invalid user ID"))
		return
	}
	
	user, err := c.userUseCase.GetUserByID(uint(id))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, domain.NewErrorResponse("database_error", err.Error()))
		return
	}
	
	if user == nil {
		ctx.JSON(http.StatusNotFound, domain.NewErrorResponse("not_found", "User not found"))
		return
	}
	
	ctx.JSON(http.StatusOK, domain.NewSuccessResponse("User retrieved successfully", user))
}

func (c *UserController) UpdateUser(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, domain.NewErrorResponse("invalid_id", "Invalid user ID"))
		return
	}
	
	var request struct {
		Name  string `json:"name" binding:"required"`
		Email string `json:"email" binding:"required,email"`
	}
	
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, domain.NewErrorResponse("validation_error", err.Error()))
		return
	}
	
	user, err := c.userUseCase.UpdateUser(uint(id), request.Name, request.Email)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, domain.NewErrorResponse("database_error", err.Error()))
		return
	}
	
	ctx.JSON(http.StatusOK, domain.NewSuccessResponse("User updated successfully", user))
}

func (c *UserController) DeleteUser(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, domain.NewErrorResponse("invalid_id", "Invalid user ID"))
		return
	}
	
	err = c.userUseCase.DeleteUser(uint(id))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, domain.NewErrorResponse("database_error", err.Error()))
		return
	}
	
	ctx.JSON(http.StatusOK, domain.NewSuccessResponse("User deleted successfully", nil))
}