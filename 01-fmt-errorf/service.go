package main

import (
	"context"
	"database/sql"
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
		return fmt.Errorf("error-get-user-by-id: %w", err)
	}

	return nil
}
