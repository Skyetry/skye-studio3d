package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	DB *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{DB: db}
}

func (r *UserRepository) CreateUser(user User) error {
	query := `
		INSERT INTO users (
			name,
			email,
			password_hash,
			role
		)
		VALUES ($1, $2, $3, $4)
	`

	_, err := r.DB.Exec(
		context.Background(),
		query,
		user.Name,
		user.Email,
		user.PasswordHash,
		user.Role,
	)

	return err
}

func (r *UserRepository) GetByEmail(email string) (*User, error) {
	query := `
		SELECT
			id,
			name,
			email,
			password_hash,
			role
		FROM users
		WHERE email = $1
	`

	var user User

	err := r.DB.QueryRow(
		context.Background(),
		query,
		email,
	).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.PasswordHash,
		&user.Role,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}
