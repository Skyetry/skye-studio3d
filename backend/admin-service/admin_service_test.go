package main

import (
	"errors"
	"testing"
	"time"

	"go.uber.org/zap"
)

type MockAdminRepository struct {
	users        []User
	orders       []Order
	customOrders []CustomOrder
	models       []Model

	getUsersErr        error
	updateUserRoleErr  error
	getOrdersErr       error
	updateOrderErr     error
	getCustomOrdersErr error
	updateCustomErr    error
	getModelsErr       error
	createModelErr     error
	updateModelErr     error
	deleteModelErr     error

	updatedUserID       int
	updatedRole         string
	updatedOrderID      int
	updatedOrderStatus  string
	updatedCustomID     int
	updatedCustomStatus string
	deletedModelID      int
	createdInput        ModelInput
	updatedModelID      int
	updatedInput        ModelInput
}

func (m *MockAdminRepository) GetUsers() ([]User, error) {
	if m.getUsersErr != nil {
		return nil, m.getUsersErr
	}

	return m.users, nil
}

func (m *MockAdminRepository) UpdateUserRole(id int, role string) error {
	m.updatedUserID = id
	m.updatedRole = role

	if m.updateUserRoleErr != nil {
		return m.updateUserRoleErr
	}

	return nil
}

func (m *MockAdminRepository) GetOrders() ([]Order, error) {
	if m.getOrdersErr != nil {
		return nil, m.getOrdersErr
	}

	return m.orders, nil
}

func (m *MockAdminRepository) UpdateOrderStatus(id int, status string) error {
	m.updatedOrderID = id
	m.updatedOrderStatus = status

	if m.updateOrderErr != nil {
		return m.updateOrderErr
	}

	return nil
}

func (m *MockAdminRepository) GetCustomOrders() ([]CustomOrder, error) {
	if m.getCustomOrdersErr != nil {
		return nil, m.getCustomOrdersErr
	}

	return m.customOrders, nil
}

func (m *MockAdminRepository) UpdateCustomOrderStatus(id int, status string) error {
	m.updatedCustomID = id
	m.updatedCustomStatus = status

	if m.updateCustomErr != nil {
		return m.updateCustomErr
	}

	return nil
}

func (m *MockAdminRepository) GetModels() ([]Model, error) {
	if m.getModelsErr != nil {
		return nil, m.getModelsErr
	}

	return m.models, nil
}

func (m *MockAdminRepository) CreateModel(input ModelInput) (*Model, error) {
	m.createdInput = input

	if m.createModelErr != nil {
		return nil, m.createModelErr
	}

	return &Model{
		ID:            1,
		Title:         input.Title,
		ImageURL:      input.ImageURL,
		Category:      input.Category,
		Price:         input.Price,
		IsDiscounted:  input.IsDiscounted,
		DiscountPrice: input.DiscountPrice,
		Views:         input.Views,
		Comments:      input.Comments,
		Stars:         input.Stars,
		CreatedAt:     time.Now(),
	}, nil
}

func (m *MockAdminRepository) UpdateModel(id int, input ModelInput) (*Model, error) {
	m.updatedModelID = id
	m.updatedInput = input

	if m.updateModelErr != nil {
		return nil, m.updateModelErr
	}

	return &Model{
		ID:            id,
		Title:         input.Title,
		ImageURL:      input.ImageURL,
		Category:      input.Category,
		Price:         input.Price,
		IsDiscounted:  input.IsDiscounted,
		DiscountPrice: input.DiscountPrice,
		Views:         input.Views,
		Comments:      input.Comments,
		Stars:         input.Stars,
		CreatedAt:     time.Now(),
	}, nil
}

func (m *MockAdminRepository) DeleteModel(id int) error {
	m.deletedModelID = id

	if m.deleteModelErr != nil {
		return m.deleteModelErr
	}

	return nil
}

func setupAdminServiceTest() {
	Logger = zap.NewNop()
}

func validModelInput() ModelInput {
	return ModelInput{
		Title:         "Magic girl",
		ImageURL:      "/images/z1.png",
		Category:      "characters",
		Price:         13999,
		IsDiscounted:  false,
		DiscountPrice: 0,
		Views:         10,
		Comments:      2,
		Stars:         5,
	}
}

func TestAdminGetUsersSuccess(t *testing.T) {
	setupAdminServiceTest()

	repo := &MockAdminRepository{
		users: []User{
			{ID: 1, Name: "skye", Email: "test@mail.com", Role: "admin"},
		},
	}

	service := NewAdminService(repo)

	users, err := service.GetUsers()
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if len(users) != 1 {
		t.Fatalf("expected 1 user, got %d", len(users))
	}
}

func TestAdminGetUsersRepositoryError(t *testing.T) {
	setupAdminServiceTest()

	repo := &MockAdminRepository{
		getUsersErr: errors.New("database error"),
	}

	service := NewAdminService(repo)

	_, err := service.GetUsers()
	if err == nil {
		t.Fatal("expected repository error")
	}
}

func TestAdminUpdateUserRoleSuccess(t *testing.T) {
	setupAdminServiceTest()

	repo := &MockAdminRepository{}
	service := NewAdminService(repo)

	err := service.UpdateUserRole(1, "admin")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if repo.updatedUserID != 1 {
		t.Fatalf("expected user id 1, got %d", repo.updatedUserID)
	}

	if repo.updatedRole != "admin" {
		t.Fatalf("expected role admin, got %s", repo.updatedRole)
	}
}

func TestAdminUpdateUserRoleTrimmed(t *testing.T) {
	setupAdminServiceTest()

	repo := &MockAdminRepository{}
	service := NewAdminService(repo)

	err := service.UpdateUserRole(1, " admin ")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if repo.updatedRole != "admin" {
		t.Fatalf("expected trimmed role admin, got %s", repo.updatedRole)
	}
}

func TestAdminUpdateUserRoleInvalid(t *testing.T) {
	setupAdminServiceTest()

	repo := &MockAdminRepository{}
	service := NewAdminService(repo)

	err := service.UpdateUserRole(1, "manager")
	if err == nil {
		t.Fatal("expected invalid role error")
	}
}

func TestAdminUpdateUserRoleRepositoryError(t *testing.T) {
	setupAdminServiceTest()

	repo := &MockAdminRepository{
		updateUserRoleErr: errors.New("database error"),
	}

	service := NewAdminService(repo)

	err := service.UpdateUserRole(1, "admin")
	if err == nil {
		t.Fatal("expected repository error")
	}
}

func TestAdminGetOrdersSuccess(t *testing.T) {
	setupAdminServiceTest()

	repo := &MockAdminRepository{
		orders: []Order{
			{ID: 1, UserEmail: "test@mail.com", TotalPrice: 1000, Status: "success"},
		},
	}

	service := NewAdminService(repo)

	orders, err := service.GetOrders()
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if len(orders) != 1 {
		t.Fatalf("expected 1 order, got %d", len(orders))
	}
}

func TestAdminGetOrdersRepositoryError(t *testing.T) {
	setupAdminServiceTest()

	repo := &MockAdminRepository{
		getOrdersErr: errors.New("database error"),
	}

	service := NewAdminService(repo)

	_, err := service.GetOrders()
	if err == nil {
		t.Fatal("expected repository error")
	}
}

func TestAdminUpdateOrderStatusSuccess(t *testing.T) {
	setupAdminServiceTest()

	repo := &MockAdminRepository{}
	service := NewAdminService(repo)

	err := service.UpdateOrderStatus(1, "success")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if repo.updatedOrderID != 1 {
		t.Fatalf("expected order id 1, got %d", repo.updatedOrderID)
	}

	if repo.updatedOrderStatus != "success" {
		t.Fatalf("expected status success, got %s", repo.updatedOrderStatus)
	}
}

func TestAdminUpdateOrderStatusInvalid(t *testing.T) {
	setupAdminServiceTest()

	repo := &MockAdminRepository{}
	service := NewAdminService(repo)

	err := service.UpdateOrderStatus(1, "bad_status")
	if err == nil {
		t.Fatal("expected invalid status error")
	}
}

func TestAdminUpdateOrderStatusRepositoryError(t *testing.T) {
	setupAdminServiceTest()

	repo := &MockAdminRepository{
		updateOrderErr: errors.New("database error"),
	}

	service := NewAdminService(repo)

	err := service.UpdateOrderStatus(1, "success")
	if err == nil {
		t.Fatal("expected repository error")
	}
}

func TestAdminGetCustomOrdersSuccess(t *testing.T) {
	setupAdminServiceTest()

	repo := &MockAdminRepository{
		customOrders: []CustomOrder{
			{ID: 1, UserEmail: "test@mail.com", Description: "Need model", Status: "pending"},
		},
	}

	service := NewAdminService(repo)

	orders, err := service.GetCustomOrders()
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if len(orders) != 1 {
		t.Fatalf("expected 1 custom order, got %d", len(orders))
	}
}

func TestAdminGetCustomOrdersRepositoryError(t *testing.T) {
	setupAdminServiceTest()

	repo := &MockAdminRepository{
		getCustomOrdersErr: errors.New("database error"),
	}

	service := NewAdminService(repo)

	_, err := service.GetCustomOrders()
	if err == nil {
		t.Fatal("expected repository error")
	}
}

func TestAdminUpdateCustomOrderStatusSuccess(t *testing.T) {
	setupAdminServiceTest()

	repo := &MockAdminRepository{}
	service := NewAdminService(repo)

	err := service.UpdateCustomOrderStatus(1, "in_progress")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if repo.updatedCustomID != 1 {
		t.Fatalf("expected custom order id 1, got %d", repo.updatedCustomID)
	}

	if repo.updatedCustomStatus != "in_progress" {
		t.Fatalf("expected status in_progress, got %s", repo.updatedCustomStatus)
	}
}

func TestAdminUpdateCustomOrderStatusInvalid(t *testing.T) {
	setupAdminServiceTest()

	repo := &MockAdminRepository{}
	service := NewAdminService(repo)

	err := service.UpdateCustomOrderStatus(1, "bad_status")
	if err == nil {
		t.Fatal("expected invalid status error")
	}
}

func TestAdminUpdateCustomOrderStatusRepositoryError(t *testing.T) {
	setupAdminServiceTest()

	repo := &MockAdminRepository{
		updateCustomErr: errors.New("database error"),
	}

	service := NewAdminService(repo)

	err := service.UpdateCustomOrderStatus(1, "pending")
	if err == nil {
		t.Fatal("expected repository error")
	}
}

func TestAdminGetModelsSuccess(t *testing.T) {
	setupAdminServiceTest()

	repo := &MockAdminRepository{
		models: []Model{
			{ID: 1, Title: "Magic girl", Category: "characters", Price: 13999},
		},
	}

	service := NewAdminService(repo)

	models, err := service.GetModels()
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if len(models) != 1 {
		t.Fatalf("expected 1 model, got %d", len(models))
	}
}

func TestAdminGetModelsRepositoryError(t *testing.T) {
	setupAdminServiceTest()

	repo := &MockAdminRepository{
		getModelsErr: errors.New("database error"),
	}

	service := NewAdminService(repo)

	_, err := service.GetModels()
	if err == nil {
		t.Fatal("expected repository error")
	}
}

func TestAdminCreateModelSuccess(t *testing.T) {
	setupAdminServiceTest()

	repo := &MockAdminRepository{}
	service := NewAdminService(repo)

	model, err := service.CreateModel(validModelInput())
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if model.ID != 1 {
		t.Fatalf("expected model id 1, got %d", model.ID)
	}

	if repo.createdInput.Title != "Magic girl" {
		t.Fatalf("expected title Magic girl, got %s", repo.createdInput.Title)
	}
}

func TestAdminCreateModelTrimmed(t *testing.T) {
	setupAdminServiceTest()

	repo := &MockAdminRepository{}
	service := NewAdminService(repo)

	input := validModelInput()
	input.Title = " Magic girl "
	input.Category = " characters "
	input.ImageURL = " /images/z1.png "

	_, err := service.CreateModel(input)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if repo.createdInput.Title != "Magic girl" {
		t.Fatalf("expected trimmed title, got %s", repo.createdInput.Title)
	}

	if repo.createdInput.Category != "characters" {
		t.Fatalf("expected trimmed category, got %s", repo.createdInput.Category)
	}

	if repo.createdInput.ImageURL != "/images/z1.png" {
		t.Fatalf("expected trimmed image url, got %s", repo.createdInput.ImageURL)
	}
}

func TestAdminCreateModelEmptyTitle(t *testing.T) {
	setupAdminServiceTest()

	repo := &MockAdminRepository{}
	service := NewAdminService(repo)

	input := validModelInput()
	input.Title = ""

	_, err := service.CreateModel(input)
	if err == nil {
		t.Fatal("expected title error")
	}
}

func TestAdminCreateModelEmptyCategory(t *testing.T) {
	setupAdminServiceTest()

	repo := &MockAdminRepository{}
	service := NewAdminService(repo)

	input := validModelInput()
	input.Category = ""

	_, err := service.CreateModel(input)
	if err == nil {
		t.Fatal("expected category error")
	}
}

func TestAdminCreateModelInvalidPrice(t *testing.T) {
	setupAdminServiceTest()

	repo := &MockAdminRepository{}
	service := NewAdminService(repo)

	input := validModelInput()
	input.Price = 0

	_, err := service.CreateModel(input)
	if err == nil {
		t.Fatal("expected price error")
	}
}

func TestAdminCreateModelInvalidDiscountPrice(t *testing.T) {
	setupAdminServiceTest()

	repo := &MockAdminRepository{}
	service := NewAdminService(repo)

	input := validModelInput()
	input.IsDiscounted = true
	input.DiscountPrice = 0

	_, err := service.CreateModel(input)
	if err == nil {
		t.Fatal("expected discount price error")
	}
}

func TestAdminCreateModelRepositoryError(t *testing.T) {
	setupAdminServiceTest()

	repo := &MockAdminRepository{
		createModelErr: errors.New("database error"),
	}

	service := NewAdminService(repo)

	_, err := service.CreateModel(validModelInput())
	if err == nil {
		t.Fatal("expected repository error")
	}
}

func TestAdminUpdateModelSuccess(t *testing.T) {
	setupAdminServiceTest()

	repo := &MockAdminRepository{}
	service := NewAdminService(repo)

	model, err := service.UpdateModel(1, validModelInput())
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if model.ID != 1 {
		t.Fatalf("expected model id 1, got %d", model.ID)
	}

	if repo.updatedModelID != 1 {
		t.Fatalf("expected updated model id 1, got %d", repo.updatedModelID)
	}
}

func TestAdminUpdateModelEmptyTitle(t *testing.T) {
	setupAdminServiceTest()

	repo := &MockAdminRepository{}
	service := NewAdminService(repo)

	input := validModelInput()
	input.Title = ""

	_, err := service.UpdateModel(1, input)
	if err == nil {
		t.Fatal("expected title error")
	}
}

func TestAdminUpdateModelEmptyCategory(t *testing.T) {
	setupAdminServiceTest()

	repo := &MockAdminRepository{}
	service := NewAdminService(repo)

	input := validModelInput()
	input.Category = ""

	_, err := service.UpdateModel(1, input)
	if err == nil {
		t.Fatal("expected category error")
	}
}

func TestAdminUpdateModelInvalidPrice(t *testing.T) {
	setupAdminServiceTest()

	repo := &MockAdminRepository{}
	service := NewAdminService(repo)

	input := validModelInput()
	input.Price = 0

	_, err := service.UpdateModel(1, input)
	if err == nil {
		t.Fatal("expected price error")
	}
}

func TestAdminUpdateModelInvalidDiscountPrice(t *testing.T) {
	setupAdminServiceTest()

	repo := &MockAdminRepository{}
	service := NewAdminService(repo)

	input := validModelInput()
	input.IsDiscounted = true
	input.DiscountPrice = 0

	_, err := service.UpdateModel(1, input)
	if err == nil {
		t.Fatal("expected discount price error")
	}
}

func TestAdminUpdateModelRepositoryError(t *testing.T) {
	setupAdminServiceTest()

	repo := &MockAdminRepository{
		updateModelErr: errors.New("database error"),
	}

	service := NewAdminService(repo)

	_, err := service.UpdateModel(1, validModelInput())
	if err == nil {
		t.Fatal("expected repository error")
	}
}

func TestAdminDeleteModelSuccess(t *testing.T) {
	setupAdminServiceTest()

	repo := &MockAdminRepository{}
	service := NewAdminService(repo)

	err := service.DeleteModel(1)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if repo.deletedModelID != 1 {
		t.Fatalf("expected deleted model id 1, got %d", repo.deletedModelID)
	}
}

func TestAdminDeleteModelRepositoryError(t *testing.T) {
	setupAdminServiceTest()

	repo := &MockAdminRepository{
		deleteModelErr: errors.New("database error"),
	}

	service := NewAdminService(repo)

	err := service.DeleteModel(1)
	if err == nil {
		t.Fatal("expected repository error")
	}
}

func TestIsValidStatus(t *testing.T) {
	validStatuses := []string{
		"pending",
		"in_progress",
		"processing",
		"success",
		"completed",
		"canceled",
		"cancelled",
		"rejected",
	}

	for _, status := range validStatuses {
		if !isValidStatus(status) {
			t.Fatalf("expected status %s to be valid", status)
		}
	}

	if isValidStatus("bad_status") {
		t.Fatal("expected bad_status to be invalid")
	}
}
