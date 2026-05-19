package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPostgres() (*pgxpool.Pool, error) {
	return pgxpool.New(
		context.Background(),
		"postgres://postgres:1234@localhost:5432/skye3d",
	)
}
