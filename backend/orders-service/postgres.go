package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

func NewPostgres() (*pgxpool.Pool, error) {
	databaseURL := "postgres://postgres:3101@localhost:5432/skye3d?sslmode=disable"

	db, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		Logger.Error("failed to create postgres pool", zap.Error(err))
		return nil, err
	}

	if err := db.Ping(context.Background()); err != nil {
		Logger.Error("failed to ping postgres", zap.Error(err))
		db.Close()
		return nil, err
	}

	Logger.Info("postgres connection pool created")

	return db, nil
}
