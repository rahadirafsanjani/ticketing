package usecase

import (
	"context"
	"errors"

	"go-ticketing/internal/domain/entity"
	"go-ticketing/internal/domain/repository"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// UserUsecase handles user business logic
type UserUsecase struct {
	userRepo repository.IUserRepository
}

// NewUserUsecase creates a new user usecase
func NewUserUsecase(userRepo repository.IUserRepository) *UserUsecase {
	return &UserUsecase{
		userRepo: userRepo,
	}
}

// CreateUser creates a new user
func (uc *UserUsecase) CreateUser(ctx context.Context, email, name, password string) (*entity.User, error) {
	// Check if user already exists
	existingUser, _ := uc.userRepo.FindByEmail(ctx, email)
	if existingUser != nil {
		return nil, errors.New("user with this email already exists")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &entity.User{
		Email:    email,
		Name:     name,
		Password: string(hashedPassword),
	}

	if err := uc.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

// GetUserByID retrieves a user by ID
func (uc *UserUsecase) GetUserByID(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	return uc.userRepo.FindByID(ctx, id)
}

// GetUserByEmail retrieves a user by email
func (uc *UserUsecase) GetUserByEmail(ctx context.Context, email string) (*entity.User, error) {
	return uc.userRepo.FindByEmail(ctx, email)
}

// UpdateUser updates user information
func (uc *UserUsecase) UpdateUser(ctx context.Context, user *entity.User) error {
	return uc.userRepo.Update(ctx, user)
}

// DeleteUser deletes a user
func (uc *UserUsecase) DeleteUser(ctx context.Context, id uuid.UUID) error {
	return uc.userRepo.Delete(ctx, id)
}

// ListUsers retrieves a list of users
func (uc *UserUsecase) ListUsers(ctx context.Context, limit, offset int) ([]*entity.User, error) {
	return uc.userRepo.List(ctx, limit, offset)
}
