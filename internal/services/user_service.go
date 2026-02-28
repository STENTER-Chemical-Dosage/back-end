package services

import (
	"context"

	"back-end/internal/models"
	"back-end/internal/repositories"

	"github.com/google/uuid"
)

type UserService struct {
	repo repositories.UserRepository
}

// NewUserService wires user business logic.
func NewUserService(repo repositories.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) GetByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *UserService) ListAll(ctx context.Context) ([]models.User, error) {
	return s.repo.ListAll(ctx)
}
