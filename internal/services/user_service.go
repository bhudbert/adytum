package services

import (
	"context"

	"adytum/internal/domain"
)

// UserService orchestre la logique métier autour des utilisateurs.
// Il délègue la persistance à un domain.UserRepository.
type UserService struct {
	repo domain.UserRepository
}

func NewUserService(repo domain.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) List(ctx context.Context) ([]domain.User, error) {
	return s.repo.List(ctx)
}

func (s *UserService) Create(ctx context.Context, name, email string) (domain.User, error) {
	return s.repo.Create(ctx, name, email)
}

func (s *UserService) FindByID(ctx context.Context, id int64) (domain.User, error) {
	return s.repo.FindByID(ctx, id)
}

