package repository

import (
	"testing"

	"github.com/actors315/go-backend-skeleton/domain"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type TaskRepositoryTestSuite struct {
	suite.Suite
	db        *gorm.DB
	repository domain.TaskRepository
}

func (suite *TaskRepositoryTestSuite) SetupTest() {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	assert.NoError(suite.T(), err)
	
	err = db.AutoMigrate(&domain.User{}, &domain.Task{})
	assert.NoError(suite.T(), err)
	
	suite.db = db
	suite.repository = NewTaskRepository(db)
}

func (suite *TaskRepositoryTestSuite) TestCreateTask() {
	// First create a user
	user := &domain.User{
		Name:     "Test User",
		Email:    "test@example.com",
		Password: "password123",
	}
	err := suite.db.Create(user).Error
	assert.NoError(suite.T(), err)
	
	task := &domain.Task{
		Title:       "Test Task",
		Description: "Test Description",
		UserID:      user.ID,
	}
	
	err = suite.repository.Create(task)
	assert.NoError(suite.T(), err)
	assert.NotZero(suite.T(), task.ID)
}

func (suite *TaskRepositoryTestSuite) TestFindByID() {
	// First create a user and task
	user := &domain.User{
		Name:     "Test User",
		Email:    "test@example.com",
		Password: "password123",
	}
	err := suite.db.Create(user).Error
	assert.NoError(suite.T(), err)
	
	task := &domain.Task{
		Title:       "Test Task",
		Description: "Test Description",
		UserID:      user.ID,
	}
	err = suite.repository.Create(task)
	assert.NoError(suite.T(), err)
	
	// Test finding the task
	foundTask, err := suite.repository.FindByID(task.ID)
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), foundTask)
	assert.Equal(suite.T(), task.Title, foundTask.Title)
	assert.Equal(suite.T(), task.Description, foundTask.Description)
}

func (suite *TaskRepositoryTestSuite) TestFindByUserID() {
	// First create a user
	user := &domain.User{
		Name:     "Test User",
		Email:    "test@example.com",
		Password: "password123",
	}
	err := suite.db.Create(user).Error
	assert.NoError(suite.T(), err)
	
	// Create multiple tasks for the user
	tasks := []domain.Task{
		{Title: "Task 1", Description: "Description 1", UserID: user.ID},
		{Title: "Task 2", Description: "Description 2", UserID: user.ID},
		{Title: "Task 3", Description: "Description 3", UserID: user.ID},
	}
	
	for i := range tasks {
		err = suite.repository.Create(&tasks[i])
		assert.NoError(suite.T(), err)
	}
	
	// Test finding tasks by user ID
	foundTasks, err := suite.repository.FindByUserID(user.ID)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), foundTasks, 3)
}

func (suite *TaskRepositoryTestSuite) TestUpdateTask() {
	// First create a user and task
	user := &domain.User{
		Name:     "Test User",
		Email:    "test@example.com",
		Password: "password123",
	}
	err := suite.db.Create(user).Error
	assert.NoError(suite.T(), err)
	
	task := &domain.Task{
		Title:       "Test Task",
		Description: "Test Description",
		UserID:      user.ID,
	}
	err = suite.repository.Create(task)
	assert.NoError(suite.T(), err)
	
	// Update the task
	task.Title = "Updated Task"
	task.Description = "Updated Description"
	task.Completed = true
	err = suite.repository.Update(task)
	assert.NoError(suite.T(), err)
	
	// Verify the update
	updatedTask, err := suite.repository.FindByID(task.ID)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "Updated Task", updatedTask.Title)
	assert.Equal(suite.T(), "Updated Description", updatedTask.Description)
	assert.True(suite.T(), updatedTask.Completed)
}

func (suite *TaskRepositoryTestSuite) TestDeleteTask() {
	// First create a user and task
	user := &domain.User{
		Name:     "Test User",
		Email:    "test@example.com",
		Password: "password123",
	}
	err := suite.db.Create(user).Error
	assert.NoError(suite.T(), err)
	
	task := &domain.Task{
		Title:       "Test Task",
		Description: "Test Description",
		UserID:      user.ID,
	}
	err = suite.repository.Create(task)
	assert.NoError(suite.T(), err)
	
	// Delete the task
	err = suite.repository.Delete(task.ID)
	assert.NoError(suite.T(), err)
	
	// Verify the task is deleted
	deletedTask, err := suite.repository.FindByID(task.ID)
	assert.NoError(suite.T(), err)
	assert.Nil(suite.T(), deletedTask)
}

func TestTaskRepositoryTestSuite(t *testing.T) {
	suite.Run(t, new(TaskRepositoryTestSuite))
}