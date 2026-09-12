package application

import (
	"context"
	"fmt"

	classificationdomain "adytum/internal/shared/classification/domain"
)

// MetadataTypeService orchestre la logique métier pour les types génériques.
type MetadataTypeService struct {
	repo classificationdomain.MetadataTypeRepository
}

func NewMetadataTypeService(repo classificationdomain.MetadataTypeRepository) *MetadataTypeService {
	return &MetadataTypeService{repo: repo}
}

func (s *MetadataTypeService) List(ctx context.Context) ([]classificationdomain.MetadataType, error) {
	types, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("metadata type service list: %w", err)
	}
	return types, nil
}

func (s *MetadataTypeService) ListForEntity(ctx context.Context, entityType string) ([]classificationdomain.MetadataType, error) {
	types, err := s.repo.ListForEntity(ctx, entityType)
	if err != nil {
		return nil, fmt.Errorf("metadata type service list for entity: %w", err)
	}
	return types, nil
}

func (s *MetadataTypeService) ListChildren(ctx context.Context, parentID *string, entityType string) ([]classificationdomain.MetadataType, error) {
	types, err := s.repo.ListChildren(ctx, parentID, entityType)
	if err != nil {
		return nil, fmt.Errorf("metadata type service list children: %w", err)
	}
	return types, nil
}

func (s *MetadataTypeService) ListEligibleParents(ctx context.Context, currentID int64, childEntityTypes string) ([]classificationdomain.MetadataType, error) {
	all, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("metadata type service list eligible parents: %w", err)
	}

	excluded := make(map[int64]bool)
	if currentID > 0 {
		excluded[currentID] = true
		changed := true
		for changed {
			changed = false
			for _, item := range all {
				if item.ParentID != nil && !excluded[item.ID] {
					pID := item.ParentIDInt64()
					if excluded[pID] {
						excluded[item.ID] = true
						changed = true
					}
				}
			}
		}
	}

	var eligible []classificationdomain.MetadataType
	for _, item := range all {
		if excluded[item.ID] {
			continue
		}
		if childEntityTypes != "" && !classificationdomain.AreEntityTypesCompatible(item.ApplicableEntityTypes, childEntityTypes) {
			continue
		}
		eligible = append(eligible, item)
	}
	return eligible, nil
}

func (s *MetadataTypeService) Create(ctx context.Context, mt classificationdomain.MetadataType) (classificationdomain.MetadataType, error) {
	mtype, err := s.repo.Create(ctx, mt)
	if err != nil {
		return classificationdomain.MetadataType{}, fmt.Errorf("metadata type service create: %w", err)
	}
	return mtype, nil
}

func (s *MetadataTypeService) FindByID(ctx context.Context, id int64) (classificationdomain.MetadataType, error) {
	mtype, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return classificationdomain.MetadataType{}, fmt.Errorf("metadata type service find by id: %w", err)
	}
	return mtype, nil
}

func (s *MetadataTypeService) Update(ctx context.Context, mt classificationdomain.MetadataType) (classificationdomain.MetadataType, error) {
	mtype, err := s.repo.Update(ctx, mt)
	if err != nil {
		return classificationdomain.MetadataType{}, fmt.Errorf("metadata type service update: %w", err)
	}
	return mtype, nil
}

func (s *MetadataTypeService) Delete(ctx context.Context, id int64) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("metadata type service delete: %w", err)
	}
	return nil
}

// MetadataCategoryService orchestre la logique métier pour les catégories génériques.
type MetadataCategoryService struct {
	repo classificationdomain.MetadataCategoryRepository
}

func NewMetadataCategoryService(repo classificationdomain.MetadataCategoryRepository) *MetadataCategoryService {
	return &MetadataCategoryService{repo: repo}
}

func (s *MetadataCategoryService) List(ctx context.Context) ([]classificationdomain.MetadataCategory, error) {
	categories, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("metadata category service list: %w", err)
	}
	return categories, nil
}

func (s *MetadataCategoryService) ListForEntity(ctx context.Context, entityType string) ([]classificationdomain.MetadataCategory, error) {
	categories, err := s.repo.ListForEntity(ctx, entityType)
	if err != nil {
		return nil, fmt.Errorf("metadata category service list for entity: %w", err)
	}
	return categories, nil
}

func (s *MetadataCategoryService) ListByParent(ctx context.Context, parentID int64) ([]classificationdomain.MetadataCategory, error) {
	categories, err := s.repo.ListByParent(ctx, parentID)
	if err != nil {
		return nil, fmt.Errorf("metadata category service list by parent: %w", err)
	}
	return categories, nil
}

func (s *MetadataCategoryService) ListChildren(ctx context.Context, parentID *string, entityType string) ([]classificationdomain.MetadataCategory, error) {
	categories, err := s.repo.ListChildren(ctx, parentID, entityType)
	if err != nil {
		return nil, fmt.Errorf("metadata category service list children: %w", err)
	}
	return categories, nil
}

func (s *MetadataCategoryService) Create(ctx context.Context, mc classificationdomain.MetadataCategory) (classificationdomain.MetadataCategory, error) {
	cat, err := s.repo.Create(ctx, mc)
	if err != nil {
		return classificationdomain.MetadataCategory{}, fmt.Errorf("metadata category service create: %w", err)
	}
	return cat, nil
}

func (s *MetadataCategoryService) FindByID(ctx context.Context, id int64) (classificationdomain.MetadataCategory, error) {
	cat, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return classificationdomain.MetadataCategory{}, fmt.Errorf("metadata category service find by id: %w", err)
	}
	return cat, nil
}

func (s *MetadataCategoryService) Update(ctx context.Context, mc classificationdomain.MetadataCategory) (classificationdomain.MetadataCategory, error) {
	cat, err := s.repo.Update(ctx, mc)
	if err != nil {
		return classificationdomain.MetadataCategory{}, fmt.Errorf("metadata category service update: %w", err)
	}
	return cat, nil
}

func (s *MetadataCategoryService) Delete(ctx context.Context, id int64) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("metadata category service delete: %w", err)
	}
	return nil
}

func (s *MetadataCategoryService) ListEligibleParents(ctx context.Context, currentID int64, childEntityTypes string) ([]classificationdomain.MetadataCategory, error) {
	all, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("metadata category service list eligible parents: %w", err)
	}

	excluded := make(map[int64]bool)
	if currentID > 0 {
		excluded[currentID] = true
		changed := true
		for changed {
			changed = false
			for _, item := range all {
				if item.ParentID != nil && !excluded[item.ID] {
					pID := item.ParentIDInt64()
					if excluded[pID] {
						excluded[item.ID] = true
						changed = true
					}
				}
			}
		}
	}

	var eligible []classificationdomain.MetadataCategory
	for _, item := range all {
		if excluded[item.ID] {
			continue
		}
		if childEntityTypes != "" && !classificationdomain.AreEntityTypesCompatible(item.ApplicableEntityTypes, childEntityTypes) {
			continue
		}
		eligible = append(eligible, item)
	}
	return eligible, nil
}

// MetadataTagService orchestre la logique métier pour les tags génériques.
type MetadataTagService struct {
	repo classificationdomain.MetadataTagRepository
}

func NewMetadataTagService(repo classificationdomain.MetadataTagRepository) *MetadataTagService {
	return &MetadataTagService{repo: repo}
}

func (s *MetadataTagService) List(ctx context.Context) ([]classificationdomain.MetadataTag, error) {
	tags, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("metadata tag service list: %w", err)
	}
	return tags, nil
}

func (s *MetadataTagService) ListForEntity(ctx context.Context, entityType string) ([]classificationdomain.MetadataTag, error) {
	tags, err := s.repo.ListForEntity(ctx, entityType)
	if err != nil {
		return nil, fmt.Errorf("metadata tag service list for entity: %w", err)
	}
	return tags, nil
}

func (s *MetadataTagService) Create(ctx context.Context, tag classificationdomain.MetadataTag) (classificationdomain.MetadataTag, error) {
	createdTag, err := s.repo.Create(ctx, tag)
	if err != nil {
		return classificationdomain.MetadataTag{}, fmt.Errorf("metadata tag service create: %w", err)
	}
	return createdTag, nil
}

func (s *MetadataTagService) FindByID(ctx context.Context, id int64) (classificationdomain.MetadataTag, error) {
	tag, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return classificationdomain.MetadataTag{}, fmt.Errorf("metadata tag service find by id: %w", err)
	}
	return tag, nil
}

func (s *MetadataTagService) Update(ctx context.Context, mt classificationdomain.MetadataTag) (classificationdomain.MetadataTag, error) {
	tag, err := s.repo.Update(ctx, mt)
	if err != nil {
		return classificationdomain.MetadataTag{}, fmt.Errorf("metadata tag service update: %w", err)
	}
	return tag, nil
}

func (s *MetadataTagService) Delete(ctx context.Context, id int64) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("metadata tag service delete: %w", err)
	}
	return nil
}

func (s *MetadataTagService) AddTagToEntity(ctx context.Context, entityType string, entityID, tagID int64) error {
	if err := s.repo.AddTagToEntity(ctx, entityType, entityID, tagID); err != nil {
		return fmt.Errorf("metadata tag service add tag to entity: %w", err)
	}
	return nil
}

func (s *MetadataTagService) RemoveTagFromEntity(ctx context.Context, entityType string, entityID, tagID int64) error {
	if err := s.repo.RemoveTagFromEntity(ctx, entityType, entityID, tagID); err != nil {
		return fmt.Errorf("metadata tag service remove tag from entity: %w", err)
	}
	return nil
}

func (s *MetadataTagService) FindEntityTags(ctx context.Context, entityType string, entityID int64) ([]classificationdomain.MetadataTag, error) {
	tags, err := s.repo.FindEntityTags(ctx, entityType, entityID)
	if err != nil {
		return nil, fmt.Errorf("metadata tag service find entity tags: %w", err)
	}
	return tags, nil
}

func (s *MetadataTagService) FindEntitiesWithTag(ctx context.Context, entityType string, tagID int64) ([]int64, error) {
	ids, err := s.repo.FindEntitiesWithTag(ctx, entityType, tagID)
	if err != nil {
		return nil, fmt.Errorf("metadata tag service find entities with tag: %w", err)
	}
	return ids, nil
}
