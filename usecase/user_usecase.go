package usecase

import (
	"github.com/actors315/go-backend-skeleton/domain"
)

type UserUseCase interface {
	CreateUser(name, email, password string) (*domain.User, error)
	GetUserByID(id uint) (*domain.User, error)
	GetUserByEmail(email string) (*domain.User, error)
	UpdateUser(id uint, name, email string) (*domain.User, error)
	DeleteUser(id uint) error
}

type userUseCase struct {
	userRepo domain.UserRepository
}

func NewUserUseCase(userRepo domain.UserRepository) UserUseCase {
	return &userUseCase{
		userRepo: userRepo,
	}
}

func (uc *userUseCase) CreateUser(name, email, password string) (*domain.User, error) {
	user := &domain.User{
		Name:     name,
		Email:    email,
		Password: password, // In production, this should be hashed
	}
	
	err := uc.userRepo.Create(user)
	if err != nil {
		return nil, err
	}
	
	return user, nil
}

func (uc *userUseCase) GetUserByID(id uint) (*domain.User, error) {
	return uc.userRepo.FindByID(id)
}

func (uc *userUseCase) GetUserByEmail(email string) (*domain.User, error) {
	return uc.userRepo.FindByEmail(email)
}

func (uc *userUseCase) UpdateUser(id uint, name, email string) (*domain.User, error) {
	user, err := uc.userRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	
	user.Name = name
	user.Email = email
	
	err = uc.userRepo.Update(user)
	if err != nil {
		return nil, err
	}
	
	return user, nil
}

func (uc *userUseCase) DeleteUser(id uint) error {
	return uc.userRepo.Delete(id)
}