package defaulterr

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

	return nil, errors.New("some random error")
}
