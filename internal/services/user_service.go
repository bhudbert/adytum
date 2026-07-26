package services

import (
	"context"
	"fmt"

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
	users, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("user service list: %w", err)
	}
	return users, nil
}

func (s *UserService) Create(ctx context.Context, input domain.User) (domain.User, error) {
	user, err := s.repo.Create(ctx, input)
	if err != nil {
		return domain.User{}, fmt.Errorf("user service create: %w", err)
	}
	return user, nil
}

func (s *UserService) FindByID(ctx context.Context, id int64) (domain.User, error) {
	user, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return domain.User{}, fmt.Errorf("user service find by id: %w", err)
	}
	return user, nil
}

func (s *UserService) Update(ctx context.Context, input domain.User) (domain.User, error) {
	user, err := s.repo.Update(ctx, input)
	if err != nil {
		return domain.User{}, fmt.Errorf("user service update: %w", err)
	}
	return user, nil
}

func (s *UserService) Delete(ctx context.Context, id int64) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("user service delete: %w", err)
	}
	return nil
}
