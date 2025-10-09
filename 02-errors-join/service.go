package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

type UserService struct {
	userRepository UserRepository
}

func NewUserService(db *sql.DB) UserService {
	return UserService{
		userRepository: NewUserRepository(db),
	}
}

func (u *UserService) AddPoint(ctx context.Context, userId string, points int) error {
	_, err := u.userRepository.GetById(ctx, "id-123")
	if err != nil {
		// Create additional context-specific errors
		serviceErr := fmt.Errorf("error-get-user-by-id: %w", err)
		validationErr := errors.New("failed to add points to user")

		// Use errors.Join to combine multiple errors
		return errors.Join(serviceErr, validationErr)
	}

	return nil
}
