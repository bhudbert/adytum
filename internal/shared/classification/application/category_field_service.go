package application

import (
	"context"
	"fmt"

	classificationdomain "adytum/internal/shared/classification/domain"
)

type CategoryFieldService struct {
	repo classificationdomain.FieldDefinitionRepository
}

func NewCategoryFieldService(repo classificationdomain.FieldDefinitionRepository) *CategoryFieldService {
	return &CategoryFieldService{repo: repo}
}

func (s *CategoryFieldService) CreateField(ctx context.Context, fd *classificationdomain.FieldDefinition) error {
	if err := fd.Validate(); err != nil {
		return fmt.Errorf("category field service create: %w", err)
	}

	if err := s.repo.Create(ctx, fd); err != nil {
		return fmt.Errorf("category field service create: %w", err)
	}
	return nil
}

func (s *CategoryFieldService) UpdateField(ctx context.Context, fd *classificationdomain.FieldDefinition) error {
	if fd.ID <= 0 {
		return fmt.Errorf("category field service update: field id is required")
	}
	if err := fd.Validate(); err != nil {
		return fmt.Errorf("category field service update: %w", err)
	}

	if err := s.repo.Update(ctx, fd); err != nil {
		return fmt.Errorf("category field service update: %w", err)
	}
	return nil
}

func (s *CategoryFieldService) DeleteField(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("category field service delete: invalid field id")
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("category field service delete: %w", err)
	}
	return nil
}

func (s *CategoryFieldService) GetField(ctx context.Context, id int64) (*classificationdomain.FieldDefinition, error) {
	if id <= 0 {
		return nil, fmt.Errorf("category field service get: invalid field id")
	}

	fd, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("category field service get: %w", err)
	}
	return fd, nil
}

func (s *CategoryFieldService) ListFieldsByCategory(ctx context.Context, categoryID int64) ([]classificationdomain.FieldDefinition, error) {
	if categoryID <= 0 {
		return nil, fmt.Errorf("category field service list: invalid category id")
	}

	fields, err := s.repo.ListByCategoryID(ctx, categoryID)
	if err != nil {
		return nil, fmt.Errorf("category field service list: %w", err)
	}
	return fields, nil
}

func (s *CategoryFieldService) ReorderFields(ctx context.Context, categoryID int64, fieldIDs []int64) error {
	if categoryID <= 0 {
		return fmt.Errorf("category field service reorder: invalid category id")
	}
	if len(fieldIDs) == 0 {
		return nil
	}

	if err := s.repo.Reorder(ctx, categoryID, fieldIDs); err != nil {
		return fmt.Errorf("category field service reorder: %w", err)
	}
	return nil
}
