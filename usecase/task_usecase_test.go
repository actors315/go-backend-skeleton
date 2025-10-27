package usecase

import (
	"testing"

	"github.com/actors315/go-backend-skeleton/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockTaskRepository is a mock implementation of TaskRepository
type MockTaskRepository struct {
	mock.Mock
}

func (m *MockTaskRepository) Create(task *domain.Task) error {
	args := m.Called(task)
	return args.Error(0)
}

func (m *MockTaskRepository) FindByID(id uint) (*domain.Task, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Task), args.Error(1)
}

func (m *MockTaskRepository) FindByUserID(userID uint) ([]domain.Task, error) {
	args := m.Called(userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]domain.Task), args.Error(1)
}

func (m *MockTaskRepository) Update(task *domain.Task) error {
	args := m.Called(task)
	return args.Error(0)
}

func (m *MockTaskRepository) Delete(id uint) error {
	args := m.Called(id)
	return args.Error(0)
}

func TestTaskUseCase_CreateTask(t *testing.T) {
	mockRepo := new(MockTaskRepository)
	useCase := NewTaskUseCase(mockRepo)
	
	mockRepo.On("Create", mock.AnythingOfType("*domain.Task")).Return(nil).Run(func(args mock.Arguments) {
		task := args.Get(0).(*domain.Task)
		task.ID = 1 // Simulate database assigning ID
	})
	
	// Execute
	task, err := useCase.CreateTask("Test Task", "Test Description", 1)
	
	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, task)
	assert.Equal(t, "Test Task", task.Title)
	assert.Equal(t, "Test Description", task.Description)
	assert.Equal(t, uint(1), task.UserID)
	assert.Equal(t, uint(1), task.ID)
	mockRepo.AssertExpectations(t)
}

func TestTaskUseCase_GetTaskByID(t *testing.T) {
	mockRepo := new(MockTaskRepository)
	useCase := NewTaskUseCase(mockRepo)
	
	// Setup expectations
	expectedTask := &domain.Task{
		ID:          1,
		Title:       "Test Task",
		Description: "Test Description",
		UserID:      1,
	}
	mockRepo.On("FindByID", uint(1)).Return(expectedTask, nil)
	
	// Execute
	task, err := useCase.GetTaskByID(1)
	
	// Assert
	assert.NoError(t, err)
	assert.Equal(t, expectedTask, task)
	mockRepo.AssertExpectations(t)
}

func TestTaskUseCase_GetTasksByUserID(t *testing.T) {
	mockRepo := new(MockTaskRepository)
	useCase := NewTaskUseCase(mockRepo)
	
	// Setup expectations
	expectedTasks := []domain.Task{
		{ID: 1, Title: "Task 1", Description: "Desc 1", UserID: 1},
		{ID: 2, Title: "Task 2", Description: "Desc 2", UserID: 1},
	}
	mockRepo.On("FindByUserID", uint(1)).Return(expectedTasks, nil)
	
	// Execute
	tasks, err := useCase.GetTasksByUserID(1)
	
	// Assert
	assert.NoError(t, err)
	assert.Len(t, tasks, 2)
	assert.Equal(t, expectedTasks, tasks)
	mockRepo.AssertExpectations(t)
}

func TestTaskUseCase_UpdateTask(t *testing.T) {
	mockRepo := new(MockTaskRepository)
	useCase := NewTaskUseCase(mockRepo)
	
	// Setup expectations
	existingTask := &domain.Task{
		ID:          1,
		Title:       "Old Title",
		Description: "Old Description",
		Completed:   false,
		UserID:      1,
	}
	updatedTask := &domain.Task{
		ID:          1,
		Title:       "New Title",
		Description: "New Description",
		Completed:   true,
		UserID:      1,
	}
	
	mockRepo.On("FindByID", uint(1)).Return(existingTask, nil)
	mockRepo.On("Update", updatedTask).Return(nil)
	
	// Execute
	task, err := useCase.UpdateTask(1, "New Title", "New Description", true)
	
	// Assert
	assert.NoError(t, err)
	assert.Equal(t, "New Title", task.Title)
	assert.Equal(t, "New Description", task.Description)
	assert.True(t, task.Completed)
	mockRepo.AssertExpectations(t)
}

func TestTaskUseCase_DeleteTask(t *testing.T) {
	mockRepo := new(MockTaskRepository)
	useCase := NewTaskUseCase(mockRepo)
	
	// Setup expectations
	mockRepo.On("Delete", uint(1)).Return(nil)
	
	// Execute
	err := useCase.DeleteTask(1)
	
	// Assert
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}