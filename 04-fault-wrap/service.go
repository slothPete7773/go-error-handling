package main

import (
	"context"
	"database/sql"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fmsg"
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

	// Get user from repository
	_, err := u.userRepository.GetById(ctx, userId)
	if err != nil {
		return fault.Wrap(err, fmsg.With("failted to get user"))
	}

	return nil
}
