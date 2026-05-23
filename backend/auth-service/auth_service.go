package main

import (
	"errors"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

type UserStore interface {
	CreateUser(user User) error
	GetByEmail(email string) (*User, error)
}

type AuthService struct {
	Repo UserStore
}

func NewAuthService(repo UserStore) *AuthService {
	return &AuthService{Repo: repo}
}

func (s *AuthService) Register(name, email, password string) error {
	name = strings.TrimSpace(name)
	email = strings.TrimSpace(email)

	if name == "" {
		Logger.Warn("register validation failed: empty name")
		return errors.New("name is required")
	}

	if email == "" {
		Logger.Warn("register validation failed: empty email")
		return errors.New("email is required")
	}

	if len(password) < 6 {
		Logger.Warn("register validation failed: short password",
			zap.String("email", email),
		)
		return errors.New("password must be at least 6 characters")
	}

	existingUser, err := s.Repo.GetByEmail(email)
	if err == nil && existingUser != nil {
		Logger.Warn("register failed: user already exists",
			zap.String("email", email),
		)
		return errors.New("user already exists")
	}

	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		Logger.Error("failed to check existing user",
			zap.String("email", email),
			zap.Error(err),
		)
		return err
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		Logger.Error("failed to hash password",
			zap.String("email", email),
			zap.Error(err),
		)
		return err
	}

	user := User{
		Name:         name,
		Email:        email,
		PasswordHash: string(hashedPassword),
		Role:         "user",
	}

	if err := s.Repo.CreateUser(user); err != nil {
		Logger.Error("failed to create user",
			zap.String("email", email),
			zap.Error(err),
		)
		return err
	}

	Logger.Info("user created in auth service",
		zap.String("email", email),
		zap.String("role", user.Role),
	)

	return nil
}

func (s *AuthService) Login(email, password string) (string, error) {
	email = strings.TrimSpace(email)

	if email == "" {
		Logger.Warn("login validation failed: empty email")
		return "", errors.New("invalid credentials")
	}

	user, err := s.Repo.GetByEmail(email)
	if err != nil {
		Logger.Warn("login failed: user not found",
			zap.String("email", email),
		)
		return "", errors.New("invalid credentials")
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(password),
	)

	if err != nil {
		Logger.Warn("login failed: invalid password",
			zap.String("email", email),
		)
		return "", errors.New("invalid credentials")
	}

	claims := jwt.MapClaims{
		"id":    user.ID,
		"email": user.Email,
		"role":  user.Role,
		"exp":   time.Now().Add(time.Hour * 24).Unix(),
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	jwtToken, err := token.SignedString(
		[]byte(JWTSecret),
	)

	if err != nil {
		Logger.Error("failed to sign jwt token",
			zap.String("email", email),
			zap.Error(err),
		)
		return "", err
	}

	Logger.Info("jwt token issued",
		zap.String("email", user.Email),
		zap.String("role", user.Role),
	)

	return jwtToken, nil
}
