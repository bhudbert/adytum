package domain

import (
	"context"
	"time"
)

// MetadataType est un type générique applicable à plusieurs entités.
// Exemples: "Web App", "Mobile", "Backend", "Frontend"
type MetadataType struct {
	ID                    int64
	Name                  string
	Description           string
	ApplicableEntityTypes string // "tasks,projects" ou "persons,projects,tasks"
	CreatedAt             time.Time
	UpdatedAt             time.Time
}

// MetadataCategory est une catégorie générique applicable à plusieurs entités.
// Exemples: "Personnel", "Professionnel", "Open Source", "Bug", "Feature"
type MetadataCategory struct {
	ID                    int64
	Name                  string
	Description           string
	ApplicableEntityTypes string // "tasks,projects,persons"
	CreatedAt             time.Time
	UpdatedAt             time.Time
}

// MetadataTag est un tag générique applicable à plusieurs entités.
// Exemples: "urgent", "priorité-haute", "review-needed", "documentation"
type MetadataTag struct {
	ID                    int64
	Name                  string
	Description           string
	ApplicableEntityTypes string // "tasks,projects,persons"
	CreatedAt             time.Time
	UpdatedAt             time.Time
}

// EntityMetadataAssociation lie une entité (task, project, person, etc.) à ses métadonnées.
// Au lieu d'avoir une table par entité, une table générique suffit.
type EntityMetadataAssociation struct {
	EntityType string // "task", "project", "person", "document", etc.
	EntityID   int64
	TagID      int64
	TypeID     int64
	CategoryID int64
	CreatedAt  time.Time
}

// MetadataTypeRepository gère les types génériques.
type MetadataTypeRepository interface {
	List(context.Context) ([]MetadataType, error)
	ListForEntity(context.Context, string) ([]MetadataType, error) // entityType: "task", "project", etc.
	Create(context.Context, MetadataType) (MetadataType, error)
	FindByID(context.Context, int64) (MetadataType, error)
	Update(context.Context, MetadataType) (MetadataType, error)
	Delete(context.Context, int64) error
}

// MetadataCategoryRepository gère les catégories génériques.
type MetadataCategoryRepository interface {
	List(context.Context) ([]MetadataCategory, error)
	ListForEntity(context.Context, string) ([]MetadataCategory, error)
	Create(context.Context, MetadataCategory) (MetadataCategory, error)
	FindByID(context.Context, int64) (MetadataCategory, error)
	Update(context.Context, MetadataCategory) (MetadataCategory, error)
	Delete(context.Context, int64) error
}

// MetadataTagRepository gère les tags génériques et leurs associations.
type MetadataTagRepository interface {
	List(context.Context) ([]MetadataTag, error)
	ListForEntity(context.Context, string) ([]MetadataTag, error)
	Create(context.Context, MetadataTag) (MetadataTag, error)
	FindByID(context.Context, int64) (MetadataTag, error)
	Update(context.Context, MetadataTag) (MetadataTag, error)
	Delete(context.Context, int64) error
	// Associations génériques
	AddTagToEntity(context.Context, string, int64, int64) error // entityType, entityID, tagID
	RemoveTagFromEntity(context.Context, string, int64, int64) error
	FindEntityTags(context.Context, string, int64) ([]MetadataTag, error)
	FindEntitiesWithTag(context.Context, string, int64) ([]int64, error) // entityType, tagID -> list of entityIDs
}

// EntityMetadataAssociationRepository gère les associations entre entités et métadonnées.
type EntityMetadataAssociationRepository interface {
	AssignType(context.Context, string, int64, int64) error // entityType, entityID, typeID
	UnassignType(context.Context, string, int64) error      // entityType, entityID
	AssignCategory(context.Context, string, int64, int64) error
	UnassignCategory(context.Context, string, int64) error
	FindByEntity(context.Context, string, int64) ([]EntityMetadataAssociation, error)
}
