package main

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	Repo *UserRepository
}

func NewAuthService(repo *UserRepository) *AuthService {
	return &AuthService{Repo: repo}
}

func (s *AuthService) Register(
	name, email, password string,
) error {
	_, err := s.Repo.GetByEmail(email)

	if err == nil {
		return errors.New("user already exists")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return err
	}

	user := User{
		Name:         name,
		Email:        email,
		PasswordHash: string(hashedPassword),
		Role:         "user",
	}

	return s.Repo.CreateUser(user)
}

func (s *AuthService) Login(
	email,
	password string,
) (string, error) {
	user, err := s.Repo.GetByEmail(email)

	if err != nil {
		return "", errors.New("invalid credentials")
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(password),
	)

	if err != nil {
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
		return "", err
	}

	return jwtToken, nil
}
