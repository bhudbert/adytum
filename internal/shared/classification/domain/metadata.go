package domain

import (
	"context"
	"strconv"
	"strings"
	"time"
)

// MetadataType est un type générique applicable à plusieurs entités.
// Exemples: "Web App", "Mobile", "Backend", "Frontend"
type MetadataType struct {
	ID                    int64
	ParentID              *string
	ParentName            string // Nom du parent pour l'affichage
	Name                  string
	Description           string
	ApplicableEntityTypes string // "tasks,projects" ou "persons,projects,tasks"
	CreatedAt             time.Time
	UpdatedAt             time.Time
}

func (t MetadataType) ParentIDValue() string {
	if t.ParentID == nil {
		return ""
	}
	return *t.ParentID
}

func (t MetadataType) ParentIDInt64() int64 {
	if t.ParentID == nil {
		return 0
	}
	v, err := strconv.ParseInt(*t.ParentID, 10, 64)
	if err != nil {
		return 0
	}
	return v
}

// MetadataCategory est une catégorie générique applicable à plusieurs entités.
// Exemples: "Personnel", "Professionnel", "Open Source", "Bug", "Feature"
type MetadataCategory struct {
	ID                    int64
	ParentID              *string
	ParentName            string // Nom du parent pour l'affichage
	Name                  string
	Description           string
	ApplicableEntityTypes string // "tasks,projects,persons"
	CreatedAt             time.Time
	UpdatedAt             time.Time
}

func (c MetadataCategory) ParentIDValue() string {
	if c.ParentID == nil {
		return ""
	}
	return *c.ParentID
}

func (c MetadataCategory) ParentIDInt64() int64 {
	if c.ParentID == nil {
		return 0
	}
	v, err := strconv.ParseInt(*c.ParentID, 10, 64)
	if err != nil {
		return 0
	}
	return v
}

// NormalizeEntityType normalise le nom d'une entité (singulier/pluriel).
func NormalizeEntityType(e string) string {
	e = strings.ToLower(strings.TrimSpace(e))
	switch e {
	case "task", "tasks":
		return "tasks"
	case "project", "projects":
		return "projects"
	case "person", "persons":
		return "persons"
	case "organization", "organizations", "org", "orgs":
		return "organizations"
	case "knowledge", "knowledges", "knowledge_entry", "knowledge_entries":
		return "knowledge"
	case "note", "notes":
		return "notes"
	case "document", "documents", "doc", "docs":
		return "documents"
	case "agenda", "timeblock", "timeblocks":
		return "agenda"
	default:
		return e
	}
}

// ParseEntityTypesSet décompose un CSV d'entités en ensemble de clés normalisées.
func ParseEntityTypesSet(csv string) map[string]bool {
	res := make(map[string]bool)
	for _, part := range strings.Split(csv, ",") {
		norm := NormalizeEntityType(part)
		if norm != "" {
			res[norm] = true
		}
	}
	return res
}

// AreEntityTypesCompatible vérifie que le type ou la catégorie parent(e) supporte
// tous les types d'entités déclarés pour l'enfant (E_enfant ⊆ E_parent).
// Si l'enfant ne déclare aucune entité, il est considéré comme incompatible avec un parent.
func AreEntityTypesCompatible(parentTypesCSV, childTypesCSV string) bool {
	childSet := ParseEntityTypesSet(childTypesCSV)
	if len(childSet) == 0 {
		return false
	}
	parentSet := ParseEntityTypesSet(parentTypesCSV)
	for childType := range childSet {
		if !parentSet[childType] {
			return false
		}
	}
	return true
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
	ListChildren(ctx context.Context, parentID *string, entityType string) ([]MetadataType, error)
	Create(context.Context, MetadataType) (MetadataType, error)
	FindByID(context.Context, int64) (MetadataType, error)
	Update(context.Context, MetadataType) (MetadataType, error)
	Delete(context.Context, int64) error
}

// MetadataCategoryRepository gère les catégories génériques.
type MetadataCategoryRepository interface {
	List(context.Context) ([]MetadataCategory, error)
	ListForEntity(context.Context, string) ([]MetadataCategory, error)
	ListByParent(context.Context, int64) ([]MetadataCategory, error)
	ListChildren(ctx context.Context, parentID *string, entityType string) ([]MetadataCategory, error)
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
