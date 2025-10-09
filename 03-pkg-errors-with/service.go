package main

import (
	"context"
	"database/sql"

	"github.com/pkg/errors"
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
	// Validate points
	if points <= 0 {
		return errors.New("points must be greater than zero")
	}

	// Get user from repository
	_, err := u.userRepository.GetById(ctx, userId)
	if err != nil {
		// Use errors.WithMessage to add context without stack trace
		return errors.WithMessage(err, "failed to add points to user")
	}

	return nil
}
