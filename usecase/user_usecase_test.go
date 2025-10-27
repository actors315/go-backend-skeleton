package usecase

import (
	"testing"

	"github.com/actors315/go-backend-skeleton/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockUserRepository is a mock implementation of UserRepository
type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(user *domain.User) error {
	args := m.Called(user)
	return args.Error(0)
}

func (m *MockUserRepository) FindByID(id uint) (*domain.User, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserRepository) FindByEmail(email string) (*domain.User, error) {
	args := m.Called(email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserRepository) Update(user *domain.User) error {
	args := m.Called(user)
	return args.Error(0)
}

func (m *MockUserRepository) Delete(id uint) error {
	args := m.Called(id)
	return args.Error(0)
}

func TestUserUseCase_CreateUser(t *testing.T) {
	mockRepo := new(MockUserRepository)
	useCase := NewUserUseCase(mockRepo)
	
	mockRepo.On("Create", mock.AnythingOfType("*domain.User")).Return(nil).Run(func(args mock.Arguments) {
		user := args.Get(0).(*domain.User)
		user.ID = 1 // Simulate database assigning ID
	})
	
	// Execute
	user, err := useCase.CreateUser("Test User", "test@example.com", "password123")
	
	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, user)
	assert.Equal(t, "Test User", user.Name)
	assert.Equal(t, "test@example.com", user.Email)
	assert.Equal(t, uint(1), user.ID)
	mockRepo.AssertExpectations(t)
}

func TestUserUseCase_GetUserByID(t *testing.T) {
	mockRepo := new(MockUserRepository)
	useCase := NewUserUseCase(mockRepo)
	
	// Setup expectations
	expectedUser := &domain.User{
		ID:       1,
		Name:     "Test User",
		Email:    "test@example.com",
		Password: "password123",
	}
	mockRepo.On("FindByID", uint(1)).Return(expectedUser, nil)
	
	// Execute
	user, err := useCase.GetUserByID(1)
	
	// Assert
	assert.NoError(t, err)
	assert.Equal(t, expectedUser, user)
	mockRepo.AssertExpectations(t)
}

func TestUserUseCase_GetUserByEmail(t *testing.T) {
	mockRepo := new(MockUserRepository)
	useCase := NewUserUseCase(mockRepo)
	
	// Setup expectations
	expectedUser := &domain.User{
		ID:       1,
		Name:     "Test User",
		Email:    "test@example.com",
		Password: "password123",
	}
	mockRepo.On("FindByEmail", "test@example.com").Return(expectedUser, nil)
	
	// Execute
	user, err := useCase.GetUserByEmail("test@example.com")
	
	// Assert
	assert.NoError(t, err)
	assert.Equal(t, expectedUser, user)
	mockRepo.AssertExpectations(t)
}

func TestUserUseCase_UpdateUser(t *testing.T) {
	mockRepo := new(MockUserRepository)
	useCase := NewUserUseCase(mockRepo)
	
	// Setup expectations
	existingUser := &domain.User{
		ID:       1,
		Name:     "Old Name",
		Email:    "old@example.com",
		Password: "password123",
	}
	updatedUser := &domain.User{
		ID:       1,
		Name:     "New Name",
		Email:    "new@example.com",
		Password: "password123",
	}
	
	mockRepo.On("FindByID", uint(1)).Return(existingUser, nil)
	mockRepo.On("Update", updatedUser).Return(nil)
	
	// Execute
	user, err := useCase.UpdateUser(1, "New Name", "new@example.com")
	
	// Assert
	assert.NoError(t, err)
	assert.Equal(t, "New Name", user.Name)
	assert.Equal(t, "new@example.com", user.Email)
	mockRepo.AssertExpectations(t)
}

func TestUserUseCase_DeleteUser(t *testing.T) {
	mockRepo := new(MockUserRepository)
	useCase := NewUserUseCase(mockRepo)
	
	// Setup expectations
	mockRepo.On("Delete", uint(1)).Return(nil)
	
	// Execute
	err := useCase.DeleteUser(1)
	
	// Assert
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}