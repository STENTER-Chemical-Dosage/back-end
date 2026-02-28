package services

import (
	"context"
	"errors"

	"back-end/internal/models"
	"back-end/internal/repositories"

	"golang.org/x/crypto/bcrypt"
)

// ErrEmailTaken indicates the email is already registered.
var ErrEmailTaken = errors.New("email already registered")

// ErrInvalidCredentials indicates the login credentials are invalid.
var ErrInvalidCredentials = errors.New("invalid email or password")

type AuthService struct {
	repo      repositories.UserRepository
	jwtSecret string
}

// NewAuthService wires auth business logic.
func NewAuthService(repo repositories.UserRepository, jwtSecret string) *AuthService {
	return &AuthService{repo: repo, jwtSecret: jwtSecret}
}

// Register creates a new user, hashes the password, and returns a JWT.
func (s *AuthService) Register(ctx context.Context, user *models.User) (string, error) {
	if _, err := s.repo.GetByEmail(ctx, user.Email); err == nil {
		return "", ErrEmailTaken
	} else if err != nil && !errors.Is(err, repositories.ErrUserNotFound) {
		return "", err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	user.Password = string(hash)
	if user.Role == "" {
		user.Role = "user"
	}

	if err := s.repo.Create(ctx, user); err != nil {
		return "", err
	}

	return GenerateToken(s.jwtSecret, user)
}

// Login verifies credentials and returns a JWT.
func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	user, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repositories.ErrUserNotFound) {
			return "", ErrInvalidCredentials
		}
		return "", err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", ErrInvalidCredentials
	}

	return GenerateToken(s.jwtSecret, user)
}
