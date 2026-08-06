package application

import (
	"context"
	"fmt"

	projectsdomain "adytum/internal/core/projects/domain"
)

// ProjectService orchestre la logique métier autour des projets.
// Il délègue la persistance à un projectsdomain.ProjectRepository.
type ProjectService struct {
	repo projectsdomain.ProjectRepository
}

func NewProjectService(repo projectsdomain.ProjectRepository) *ProjectService {
	return &ProjectService{repo: repo}
}

func (s *ProjectService) List(ctx context.Context) ([]projectsdomain.Project, error) {
	projects, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("project service list: %w", err)
	}
	return projects, nil
}

func (s *ProjectService) Create(ctx context.Context, proj projectsdomain.Project) (projectsdomain.Project, error) {
	project, err := s.repo.Create(ctx, proj)
	if err != nil {
		return projectsdomain.Project{}, fmt.Errorf("project service create: %w", err)
	}
	return project, nil
}

func (s *ProjectService) FindByID(ctx context.Context, id int64) (projectsdomain.Project, error) {
	project, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return projectsdomain.Project{}, fmt.Errorf("project service find by id: %w", err)
	}
	return project, nil
}

func (s *ProjectService) Update(ctx context.Context, proj projectsdomain.Project) (projectsdomain.Project, error) {
	project, err := s.repo.Update(ctx, proj)
	if err != nil {
		return projectsdomain.Project{}, fmt.Errorf("project service update: %w", err)
	}
	return project, nil
}

func (s *ProjectService) Delete(ctx context.Context, id int64) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("project service delete: %w", err)
	}
	return nil
}
