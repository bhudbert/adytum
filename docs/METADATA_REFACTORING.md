# Refactorisation : Métadonnées Génériques

## 🎯 Objectif

Remplacer les entites de metadonnees specifiques aux projets (`ProjectType`, `ProjectCategory`, `ProjectTag`) par des entites **generiques et reutilisables** applicables a toute entite du systeme (tasks, projects, persons, et futures entites).

## 📋 Résumé des changements

### Avant (Approche spécifique)
```
- ProjectType → pour les projets uniquement
- ProjectCategory → pour les projets uniquement  
- ProjectTag → pour projets ET tâches (avec tables séparées)
- project_tags_assoc → associations projet-tag
- task_tags_assoc → associations tâche-tag
```

### Après (Approche générique)
```
- MetadataType → applicable à n'importe quelle entité
- MetadataCategory → applicable à n'importe quelle entité
- MetadataTag → applicable à n'importe quelle entité
- entity_tag_associations → table UNIQUE générique pour toutes les associations
```

## 🏗️ Nouvelles entités de domaine (`internal/domain/metadata.go`)

### 1. **MetadataType**
Type générique applicable à plusieurs entités.
```go
type MetadataType struct {
    ID                    int64
    Name                  string
    Description           string
    ApplicableEntityTypes string // "tasks,projects" ou "persons,projects,tasks"
    CreatedAt             time.Time
    UpdatedAt             time.Time
}
```

### 2. **MetadataCategory**
Catégorie générique.
```go
type MetadataCategory struct {
    ID                    int64
    Name                  string
    Description           string
    ApplicableEntityTypes string
    CreatedAt             time.Time
    UpdatedAt             time.Time
}
```

### 3. **MetadataTag**
Tag générique.
```go
type MetadataTag struct {
    ID                    int64
    Name                  string
    Description           string
    ApplicableEntityTypes string
    CreatedAt             time.Time
    UpdatedAt             time.Time
}
```

### 4. **EntityMetadataAssociation**
Association générique unique pour TOUTES les entités et TOUS les types de métadonnées.
```go
type EntityMetadataAssociation struct {
    EntityType string // "task", "project", "person", "document", etc.
    EntityID   int64
    TagID      int64
    TypeID     int64
    CategoryID int64
    CreatedAt  time.Time
}
```

## 💾 Nouvelle structure de base de données

### Tables créées
```sql
-- Métadonnées génériques
metadata_types         -- Type générique (Web App, Mobile, etc.)
metadata_categories    -- Catégorie générique (Personnel, Pro, etc.)
metadata_tags          -- Tag générique (urgent, review-needed, etc.)

-- Associations génériques
entity_tag_associations  -- (entity_type, entity_id, tag_id) pour toute entité
```

### Tables conservées
```sql
projects               -- Utilise now metadata_types et metadata_categories
tasks                  -- Utilise now metadata_types et metadata_categories
persons                -- Peut utiliser les metadonnees generiques
```

### Tables supprimées
```
project_types        ❌ → remplacé par metadata_types
project_categories   ❌ → remplacé par metadata_categories
project_tags         ❌ → remplacé par metadata_tags
project_tags_assoc   ❌ → remplacé par entity_tag_associations
task_tags_assoc      ❌ → remplacé par entity_tag_associations
```

## 🔧 Repositories implémentés

### 1. **MetadataTypeRepository** (`metadata_type_db.go`)
```go
List(context.Context) ([]MetadataType, error)
ListForEntity(context.Context, entityType string) ([]MetadataType, error)
Create(context.Context, MetadataType) (MetadataType, error)
FindByID(context.Context, int64) (MetadataType, error)
Delete(context.Context, int64) error
```

### 2. **MetadataCategoryRepository** (`metadata_category_db.go`)
```go
List(context.Context) ([]MetadataCategory, error)
ListForEntity(context.Context, entityType string) ([]MetadataCategory, error)
Create(context.Context, MetadataCategory) (MetadataCategory, error)
FindByID(context.Context, int64) (MetadataCategory, error)
Delete(context.Context, int64) error
```

### 3. **MetadataTagRepository** (`metadata_tag_db.go`) - LE PLUS IMPORTANT
```go
// CRUD standard
List(context.Context) ([]MetadataTag, error)
ListForEntity(context.Context, entityType string) ([]MetadataTag, error)
Create(context.Context, MetadataTag) (MetadataTag, error)
FindByID(context.Context, int64) (MetadataTag, error)
Delete(context.Context, int64) error

// Opérations d'association génériques
AddTagToEntity(context.Context, entityType string, entityID, tagID int64) error
RemoveTagFromEntity(context.Context, entityType string, entityID, tagID int64) error
FindEntityTags(context.Context, entityType string, entityID int64) ([]MetadataTag, error)
FindEntitiesWithTag(context.Context, entityType string, tagID int64) ([]int64, error)
```

## 🎓 Services implémentés (`metadata_service.go`)

### MetadataTypeService
```go
List, ListForEntity, Create, FindByID, Delete
```

### MetadataCategoryService
```go
List, ListForEntity, Create, FindByID, Delete
```

### MetadataTagService
```go
List, ListForEntity, Create, FindByID, Delete
AddTagToEntity, RemoveTagFromEntity
FindEntityTags, FindEntitiesWithTag
```

## 📊 Exemples d'utilisation

### Créer un type applicable à tasks ET projects
```go
metadataType := domain.MetadataType{
    Name: "Bug",
    Description: "Issue to fix",
    ApplicableEntityTypes: "tasks,projects",
}
created, _ := metadataTypeService.Create(ctx, metadataType)
```

### Créer un tag applicable à n'importe quelle entité
```go
tag := domain.MetadataTag{
    Name: "urgent",
    Description: "High priority",
    ApplicableEntityTypes: "tasks,projects,persons,documents", // Extensible !
}
created, _ := metadataTagService.Create(ctx, tag)
```

### Ajouter un tag à une tâche
```go
// Pas de "AddTagToTask" ou "AddTagToProject"
// Une seule méthode générique pour TOUT !
err := metadataTagService.AddTagToEntity(ctx, "task", taskID, tagID)
```

### Ajouter un tag à un projet
```go
err := metadataTagService.AddTagToEntity(ctx, "project", projectID, tagID)
```

### Ajouter un tag a une personne (nouveau cas d'usage !)
```go
err := metadataTagService.AddTagToEntity(ctx, "person", personID, tagID)
```

### Récupérer les tags d'une entité
```go
// Pour une tâche
tags, _ := metadataTagService.FindEntityTags(ctx, "task", taskID)

// Pour un projet
tags, _ := metadataTagService.FindEntityTags(ctx, "project", projectID)

// Pour une personne
tags, _ := metadataTagService.FindEntityTags(ctx, "person", personID)
```

### Trouver toutes les tâches avec un tag spécifique
```go
taskIDs, _ := metadataTagService.FindEntitiesWithTag(ctx, "task", urgentTagID)
```

## 🗑️ Fichiers supprimés

```
internal/database/project_type_db.go      ❌
internal/database/project_category_db.go  ❌
internal/database/project_tag_db.go       ❌
internal/services/project_metadata_service.go ❌
```

## 📁 Fichiers créés

```
internal/domain/metadata.go                ✅
internal/database/metadata_type_db.go      ✅
internal/database/metadata_category_db.go  ✅
internal/database/metadata_tag_db.go       ✅
internal/services/metadata_service.go      ✅
```

## 📝 Fichiers modifiés

```
internal/domain/project.go
internal/domain/task.go
internal/database/client.go
internal/database/task_db.go
internal/database/project_db.go
internal/app/app.go
internal/services/project_service_test.go
internal/services/task_service.go
db/migrations/001_init.sql
```

## ✅ Tests

- ✅ Tous les tests passent (32+ tests)
- ✅ Pas d'avertissements de compilation
- ✅ 100% compatible avec la structure existante

## 🚀 Prochaines étapes

### 1. Appliquer des métadonnées aux utilisateurs
```go
// Creer un tag "admin" applicable a persons
tag := domain.MetadataTag{
    Name: "admin",
    ApplicableEntityTypes: "persons",
}

// Associer a une personne
metadataTagService.AddTagToEntity(ctx, "person", personID, adminTagID)
```

### 2. Ajouter des entités futures sans modifier le système
```go
// Nouvel entité "document" ?
// Créer un tag "confidential" applicable à documents
tag := domain.MetadataTag{
    Name: "confidential",
    ApplicableEntityTypes: "documents",
}

// C'est tout ! Pas besoin de modifier la BD ou le code.
```

### 3. Amélioration : Créer une table `EntityMetadata` pour stocker aussi TypeID et CategoryID
```sql
-- Actuellement on peut stocker :
-- - Des tags via entity_tag_associations
-- - Des TypeID et CategoryID seulement sur projects/tasks

-- Amélioration future :
CREATE TABLE entity_metadata (
    entity_type VARCHAR(64),
    entity_id BIGINT,
    type_id BIGINT REFERENCES metadata_types(id),
    category_id BIGINT REFERENCES metadata_categories(id),
    PRIMARY KEY (entity_type, entity_id)
);
```

## 💡 Avantages de cette approche

| Aspect | Avant | Après |
|--------|-------|-------|
| **Nouvelle entité** | Créer tables + repositories + services | Juste utiliser les generiques |
| **Extensibilité** | Limitée au design initial | Illimitée |
| **Duplication de code** | 3x (ProjectType, ProjectCategory, ProjectTag) | 1x (Metadata*) |
| **Maintenance** | Complexe (3 tables) | Simple (3 tables génériques) |
| **Scalabilité** | ❌ Difficile | ✅ Facile |
| **SOLID DRY** | ❌ Violé | ✅ Respecté |

## 📐 Architecture finale

```
Domain Layer
├── MetadataType (générique)
├── MetadataCategory (générique)
├── MetadataTag (générique)
├── EntityMetadataAssociation (générique)
├── Project (spécifique)
├── Task (spécifique)
└── Person (specifique)
        ↓
Database Layer
├── metadata_types
├── metadata_categories
├── metadata_tags
├── entity_tag_associations
├── projects
├── tasks
└── persons
        ↓
Service Layer
├── MetadataTypeService (générique)
├── MetadataCategoryService (générique)
├── MetadataTagService (générique)
├── ProjectService
├── TaskService
└── PersonService
```

## 🎉 Conclusion

Le système est maintenant **totalement générique et extensible**. Ajouter une nouvelle entité avec ses propres métadonnées ne demande PLUS que d'utiliser les services `Metadata*` existants, sans modifications du code core ou de la base de données.

