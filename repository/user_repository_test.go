package repository

import (
	"testing"

	"github.com/actors315/go-backend-skeleton/domain"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type UserRepositoryTestSuite struct {
	suite.Suite
	db        *gorm.DB
	repository domain.UserRepository
}

func (suite *UserRepositoryTestSuite) SetupTest() {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	assert.NoError(suite.T(), err)
	
	err = db.AutoMigrate(&domain.User{})
	assert.NoError(suite.T(), err)
	
	suite.db = db
	suite.repository = NewUserRepository(db)
}

func (suite *UserRepositoryTestSuite) TestCreateUser() {
	user := &domain.User{
		Name:     "Test User",
		Email:    "test@example.com",
		Password: "password123",
	}
	
	err := suite.repository.Create(user)
	assert.NoError(suite.T(), err)
	assert.NotZero(suite.T(), user.ID)
}

func (suite *UserRepositoryTestSuite) TestFindByID() {
	// Create a user first
	user := &domain.User{
		Name:     "Test User",
		Email:    "test@example.com",
		Password: "password123",
	}
	err := suite.repository.Create(user)
	assert.NoError(suite.T(), err)
	
	// Test finding the user
	foundUser, err := suite.repository.FindByID(user.ID)
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), foundUser)
	assert.Equal(suite.T(), user.Name, foundUser.Name)
	assert.Equal(suite.T(), user.Email, foundUser.Email)
}

func (suite *UserRepositoryTestSuite) TestFindByEmail() {
	// Create a user first
	user := &domain.User{
		Name:     "Test User",
		Email:    "test@example.com",
		Password: "password123",
	}
	err := suite.repository.Create(user)
	assert.NoError(suite.T(), err)
	
	// Test finding the user by email
	foundUser, err := suite.repository.FindByEmail(user.Email)
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), foundUser)
	assert.Equal(suite.T(), user.Name, foundUser.Name)
	assert.Equal(suite.T(), user.Email, foundUser.Email)
}

func (suite *UserRepositoryTestSuite) TestUpdateUser() {
	// Create a user first
	user := &domain.User{
		Name:     "Test User",
		Email:    "test@example.com",
		Password: "password123",
	}
	err := suite.repository.Create(user)
	assert.NoError(suite.T(), err)
	
	// Update the user
	user.Name = "Updated User"
	user.Email = "updated@example.com"
	err = suite.repository.Update(user)
	assert.NoError(suite.T(), err)
	
	// Verify the update
	updatedUser, err := suite.repository.FindByID(user.ID)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "Updated User", updatedUser.Name)
	assert.Equal(suite.T(), "updated@example.com", updatedUser.Email)
}

func (suite *UserRepositoryTestSuite) TestDeleteUser() {
	// Create a user first
	user := &domain.User{
		Name:     "Test User",
		Email:    "test@example.com",
		Password: "password123",
	}
	err := suite.repository.Create(user)
	assert.NoError(suite.T(), err)
	
	// Delete the user
	err = suite.repository.Delete(user.ID)
	assert.NoError(suite.T(), err)
	
	// Verify the user is deleted
	deletedUser, err := suite.repository.FindByID(user.ID)
	assert.NoError(suite.T(), err)
	assert.Nil(suite.T(), deletedUser)
}

func TestUserRepositoryTestSuite(t *testing.T) {
	suite.Run(t, new(UserRepositoryTestSuite))
}