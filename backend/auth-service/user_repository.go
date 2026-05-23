package main

import (
	"context"

	"go.uber.org/zap"
)

type UserRepository struct {
	DB DBTX
}

func NewUserRepository(db DBTX) *UserRepository {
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

	if err != nil {
		Logger.Error("failed to insert user",
			zap.String("email", user.Email),
			zap.String("role", user.Role),
			zap.Error(err),
		)
		return err
	}

	Logger.Info("user inserted into database",
		zap.String("email", user.Email),
		zap.String("role", user.Role),
	)

	return nil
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
		Logger.Debug("failed to get user by email",
			zap.String("email", email),
			zap.Error(err),
		)
		return nil, err
	}

	return &user, nil
}
