package services

import (
	"context"
	"fmt"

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
	tasks, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("task service list: %w", err)
	}
	return tasks, nil
}

func (s *TaskService) Create(ctx context.Context, title string) (domain.Task, error) {
	task, err := s.repo.Create(ctx, title)
	if err != nil {
		return domain.Task{}, fmt.Errorf("task service create: %w", err)
	}
	return task, nil
}

func (s *TaskService) Delete(ctx context.Context, id int64) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("task service delete: %w", err)
	}
	return nil
}
