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
	task, err := s.repo.Create(ctx, title, 0) // projectID = 0 (not set)
	if err != nil {
		return domain.Task{}, fmt.Errorf("task service create: %w", err)
	}
	return task, nil
}

func (s *TaskService) CreateInProject(ctx context.Context, title string, projectID int64) (domain.Task, error) {
	task, err := s.repo.Create(ctx, title, projectID)
	if err != nil {
		return domain.Task{}, fmt.Errorf("task service create in project: %w", err)
	}
	return task, nil
}

func (s *TaskService) Delete(ctx context.Context, id int64) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("task service delete: %w", err)
	}
	return nil
}

func (s *TaskService) FindByID(ctx context.Context, id int64) (domain.Task, error) {
	task, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return domain.Task{}, fmt.Errorf("task service find by id: %w", err)
	}
	return task, nil
}

func (s *TaskService) Update(ctx context.Context, task domain.Task) (domain.Task, error) {
	updated, err := s.repo.Update(ctx, task)
	if err != nil {
		return domain.Task{}, fmt.Errorf("task service update: %w", err)
	}
	return updated, nil
}

func (s *TaskService) ListByProject(ctx context.Context, projectID int64) ([]domain.Task, error) {
	tasks, err := s.repo.ListByProject(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("task service list by project: %w", err)
	}
	return tasks, nil
}

