package usecase

import (
	"github.com/actors315/go-backend-skeleton/domain"
)

type TaskUseCase interface {
	CreateTask(title, description string, userID uint) (*domain.Task, error)
	GetTaskByID(id uint) (*domain.Task, error)
	GetTasksByUserID(userID uint) ([]domain.Task, error)
	UpdateTask(id uint, title, description string, completed bool) (*domain.Task, error)
	DeleteTask(id uint) error
}

type taskUseCase struct {
	taskRepo domain.TaskRepository
}

func NewTaskUseCase(taskRepo domain.TaskRepository) TaskUseCase {
	return &taskUseCase{
		taskRepo: taskRepo,
	}
}

func (uc *taskUseCase) CreateTask(title, description string, userID uint) (*domain.Task, error) {
	task := &domain.Task{
		Title:       title,
		Description: description,
		UserID:      userID,
	}
	
	err := uc.taskRepo.Create(task)
	if err != nil {
		return nil, err
	}
	
	return task, nil
}

func (uc *taskUseCase) GetTaskByID(id uint) (*domain.Task, error) {
	return uc.taskRepo.FindByID(id)
}

func (uc *taskUseCase) GetTasksByUserID(userID uint) ([]domain.Task, error) {
	return uc.taskRepo.FindByUserID(userID)
}

func (uc *taskUseCase) UpdateTask(id uint, title, description string, completed bool) (*domain.Task, error) {
	task, err := uc.taskRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	
	task.Title = title
	task.Description = description
	task.Completed = completed
	
	err = uc.taskRepo.Update(task)
	if err != nil {
		return nil, err
	}
	
	return task, nil
}

func (uc *taskUseCase) DeleteTask(id uint) error {
	return uc.taskRepo.Delete(id)
}