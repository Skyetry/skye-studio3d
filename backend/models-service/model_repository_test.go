package main

import (
	"errors"
	"testing"

	"github.com/pashagolub/pgxmock/v4"
	"go.uber.org/zap"
)

func setupModelRepositoryTest() {
	Logger = zap.NewNop()
}

func TestModelRepositoryGetAllModelsSuccess(t *testing.T) {
	setupModelRepositoryTest()

	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("failed to create mock pool: %v", err)
	}
	defer mock.Close()

	repo := NewModelRepository(mock)

	mock.ExpectQuery("SELECT id, title, image_url, category, price").
		WillReturnRows(
			pgxmock.NewRows([]string{
				"id",
				"title",
				"image_url",
				"category",
				"price",
				"is_discounted",
				"discount_price",
				"views",
				"comments",
				"stars",
			}).
				AddRow(1, "Magic girl", "/images/z1.png", "characters", 13999, false, 0, 23, 8, 6).
				AddRow(2, "Ice", "/images/z2.png", "characters", 8999, true, 5999, 98, 32, 4),
		)

	models, err := repo.GetAllModels()
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if len(models) != 2 {
		t.Fatalf("expected 2 models, got %d", len(models))
	}

	if models[0].Title != "Magic girl" {
		t.Fatalf("expected Magic girl, got %s", models[0].Title)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestModelRepositoryGetAllModelsQueryError(t *testing.T) {
	setupModelRepositoryTest()

	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("failed to create mock pool: %v", err)
	}
	defer mock.Close()

	repo := NewModelRepository(mock)

	mock.ExpectQuery("SELECT id, title, image_url, category, price").
		WillReturnError(errors.New("database error"))

	_, err = repo.GetAllModels()
	if err == nil {
		t.Fatal("expected query error")
	}
}

func TestModelRepositoryGetAllModelsScanError(t *testing.T) {
	setupModelRepositoryTest()

	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("failed to create mock pool: %v", err)
	}
	defer mock.Close()

	repo := NewModelRepository(mock)

	mock.ExpectQuery("SELECT id, title, image_url, category, price").
		WillReturnRows(
			pgxmock.NewRows([]string{
				"id",
				"title",
				"image_url",
				"category",
				"price",
				"is_discounted",
				"discount_price",
				"views",
				"comments",
				"stars",
			}).
				AddRow("bad-id", "Magic girl", "/images/z1.png", "characters", 13999, false, 0, 23, 8, 6),
		)

	_, err = repo.GetAllModels()
	if err == nil {
		t.Fatal("expected scan error")
	}
}

func TestModelRepositoryGetModelByIDSuccess(t *testing.T) {
	setupModelRepositoryTest()

	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("failed to create mock pool: %v", err)
	}
	defer mock.Close()

	repo := NewModelRepository(mock)

	mock.ExpectQuery("SELECT id, title, image_url, category, price").
		WithArgs(1).
		WillReturnRows(
			pgxmock.NewRows([]string{
				"id",
				"title",
				"image_url",
				"category",
				"price",
				"is_discounted",
				"discount_price",
				"views",
				"comments",
				"stars",
			}).
				AddRow(1, "Magic girl", "/images/z1.png", "characters", 13999, false, 0, 23, 8, 6),
		)

	model, err := repo.GetModelByID(1)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if model.ID != 1 {
		t.Fatalf("expected model id 1, got %d", model.ID)
	}

	if model.Title != "Magic girl" {
		t.Fatalf("expected Magic girl, got %s", model.Title)
	}
}

func TestModelRepositoryGetModelByIDError(t *testing.T) {
	setupModelRepositoryTest()

	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("failed to create mock pool: %v", err)
	}
	defer mock.Close()

	repo := NewModelRepository(mock)

	mock.ExpectQuery("SELECT id, title, image_url, category, price").
		WithArgs(999).
		WillReturnError(errors.New("not found"))

	_, err = repo.GetModelByID(999)
	if err == nil {
		t.Fatal("expected not found error")
	}
}

func TestModelRepositoryGetModelsByCategorySuccess(t *testing.T) {
	setupModelRepositoryTest()

	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("failed to create mock pool: %v", err)
	}
	defer mock.Close()

	repo := NewModelRepository(mock)

	mock.ExpectQuery("WHERE category = \\$1").
		WithArgs("characters").
		WillReturnRows(
			pgxmock.NewRows([]string{
				"id",
				"title",
				"image_url",
				"category",
				"price",
				"is_discounted",
				"discount_price",
				"views",
				"comments",
				"stars",
			}).
				AddRow(1, "Magic girl", "/images/z1.png", "characters", 13999, false, 0, 23, 8, 6),
		)

	models, err := repo.GetModelsByCategory("characters")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if len(models) != 1 {
		t.Fatalf("expected 1 model, got %d", len(models))
	}

	if models[0].Category != "characters" {
		t.Fatalf("expected characters, got %s", models[0].Category)
	}
}

func TestModelRepositoryGetModelsByCategoryQueryError(t *testing.T) {
	setupModelRepositoryTest()

	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("failed to create mock pool: %v", err)
	}
	defer mock.Close()

	repo := NewModelRepository(mock)

	mock.ExpectQuery("WHERE category = \\$1").
		WithArgs("characters").
		WillReturnError(errors.New("database error"))

	_, err = repo.GetModelsByCategory("characters")
	if err == nil {
		t.Fatal("expected query error")
	}
}

func TestModelRepositoryGetModelsByCategoryScanError(t *testing.T) {
	setupModelRepositoryTest()

	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("failed to create mock pool: %v", err)
	}
	defer mock.Close()

	repo := NewModelRepository(mock)

	mock.ExpectQuery("WHERE category = \\$1").
		WithArgs("characters").
		WillReturnRows(
			pgxmock.NewRows([]string{
				"id",
				"title",
				"image_url",
				"category",
				"price",
				"is_discounted",
				"discount_price",
				"views",
				"comments",
				"stars",
			}).
				AddRow("bad-id", "Magic girl", "/images/z1.png", "characters", 13999, false, 0, 23, 8, 6),
		)

	_, err = repo.GetModelsByCategory("characters")
	if err == nil {
		t.Fatal("expected scan error")
	}
}
