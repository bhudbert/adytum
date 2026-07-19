package services

import (
	"context"

	"adytum/internal/domain"
)

// TaskService orchestre la logique métier autour des tâches.
// Il délègue la persistance à un domain.TaskRepository.
type TaskService struct {
	repo domain.TaskRepository
}

func NewTaskService(repo domain.TaskRepository) *TaskService {
	return &TaskService{repo: repo}
}

func (s *TaskService) List(ctx context.Context) ([]domain.Task, error) {
	return s.repo.List(ctx)
}

func (s *TaskService) Create(ctx context.Context, title string) (domain.Task, error) {
	return s.repo.Create(ctx, title)
}

func (s *TaskService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

