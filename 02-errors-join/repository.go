package main

import (
	"context"
	"database/sql"
	"errors"
)

// Model

type UserModel struct {
	ID     string `json:"id"`
	Email  string `json:"email"`
	Points string `json:"points"`
}

// Main Repository

type Repository struct {
	UserRepository UserRepository
}

func NewRepository(db *sql.DB) Repository {
	return Repository{
		UserRepository: NewUserRepository(db),
	}
}

type UserRepository interface {
	GetById(ctx context.Context, id string) (*UserModel, error)
}

type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) GetById(ctx context.Context, id string) (*UserModel, error) {

	err1 := errors.New("database connection error")
	err2 := errors.New("user not found error")

	// Use errors.Join to combine multiple errors
	err := errors.Join(err1, err2)
	return nil, err
}
