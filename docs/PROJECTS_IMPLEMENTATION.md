# Gestion des Projets - Guide d'Implémentation

## Résumé des modifications

J'ai ajouté une gestion complète des **projets** dans Adytum. Les projets peuvent désormais contenir des tâches et être organisés avec des **types**, des **catégories** et des **tags**.

## Nouvelles entités de domaine

### 1. **Project** (`internal/domain/project.go`)
Entité principale pour représenter un projet :
- `ID` : Identifiant unique
- `Name` : Nom du projet (requis)
- `Description` : Description optionnelle
- `TypeID` : Référence à un type de projet
- `CategoryID` : Référence à une catégorie de projet
- `CreatedAt`, `UpdatedAt` : Timestamps

### 2. **ProjectType**
Type de projet (ex: "Web App", "Mobile", "Backend Service")
- `ID`, `Name`, `Description`, `CreatedAt`, `UpdatedAt`

### 3. **ProjectCategory**
Catégorie de projet (ex: "Personnel", "Professionnel", "Open Source")
- `ID`, `Name`, `Description`, `CreatedAt`, `UpdatedAt`

### 4. **ProjectTag**
Tag réutilisable pour marquer projets et tâches (ex: "urgent", "priorité-haute", "documentation")
- `ID`, `Name`, `Description`, `CreatedAt`, `UpdatedAt`

### 5. **Associations**
- **ProjectTagAssoc** : Lie un projet à ses tags
- **TaskTagAssoc** : Lie une tâche à ses tags

## Modifications des entités existantes

### Task (`internal/domain/task.go`)
Ajout de champs pour l'intégration aux projets :
```go
type Task struct {
    // ... champs existants ...
    ProjectID  int64  // Référence au projet parent
    TypeID     int64  // Type de tâche
    CategoryID int64  // Catégorie de tâche
}
```

L'interface `TaskRepository` a également été étendue :
```go
type TaskRepository interface {
    // ... méthodes existantes ...
    ListByProject(context.Context, int64) ([]Task, error)
    FindByID(context.Context, int64) (Task, error)
    Update(context.Context, Task) (Task, error)
}
```

## Repositories implémentés

### 1. **ProjectRepository** (`internal/database/project_db.go`)
- `List()` : Récupère tous les projets
- `Create()` : Crée un nouveau projet
- `FindByID()` : Recherche par ID
- `Update()` : Met à jour un projet
- `Delete()` : Supprime un projet

### 2. **ProjectTypeRepository** (`internal/database/project_type_db.go`)
Gestion des types de projets avec CRUD complet

### 3. **ProjectCategoryRepository** (`internal/database/project_category_db.go`)
Gestion des catégories de projets avec CRUD complet

### 4. **ProjectTagRepository** (`internal/database/project_tag_db.go`)
Gestion complète des tags et des associations :
- `List()`, `Create()`, `FindByID()`, `Delete()`
- `AddTagToProject()` / `RemoveTagFromProject()`
- `AddTagToTask()` / `RemoveTagFromTask()`
- `FindProjectTags()` : Tags d'un projet donné
- `FindTaskTags()` : Tags d'une tâche donnée

### 5. **TaskRepository** (mis à jour)
Ajout de nouvelles méthodes :
- `ListByProject(ctx, projectID)` : Liste les tâches d'un projet
- `FindByID()` : Recherche une tâche par ID
- `Update()` : Met à jour une tâche
- Signature de `Create()` modifiée pour accepter un `projectID`

## Services implémentés

### 1. **ProjectService** (`internal/services/project_service.go`)
Orchestration de la logique métier pour les projets

### 2. **ProjectTypeService** (`internal/services/project_metadata_service.go`)
Service pour gérer les types de projets

### 3. **ProjectCategoryService** (`internal/services/project_metadata_service.go`)
Service pour gérer les catégories de projets

### 4. **ProjectTagService** (`internal/services/project_metadata_service.go`)
Service complète pour gérer les tags et leurs associations

## Routes HTTP ajoutées

| Méthode | Route | Description |
|---------|-------|-------------|
| GET | `/projects` | Liste tous les projets |
| GET | `/projects/new` | Affiche le formulaire de création |
| POST | `/projects` | Crée un nouveau projet |
| DELETE | `/projects/{id}` | Supprime un projet |
| GET | `/projects/{id}` | Détails d'un projet |
| GET | `/projects/{id}/tasks` | Tâches d'un projet |

## Migration SQL

Un script de migration SQL complet a été ajouté/mis à jour dans `db/migrations/001_init.sql` :

```sql
-- Nouvelles tables
CREATE TABLE project_types (...)
CREATE TABLE project_categories (...)
CREATE TABLE project_tags (...)
CREATE TABLE projects (...)
CREATE TABLE project_tags_assoc (...)
CREATE TABLE task_tags_assoc (...)

-- Modification de tasks
ALTER TABLE tasks ADD COLUMN project_id ...
ALTER TABLE tasks ADD COLUMN type_id ...
ALTER TABLE tasks ADD COLUMN category_id ...
```

## Tests unitaires

Tests complets ajoutés pour :
- ✅ `ProjectService` (List, Create, FindByID, Update, Delete)
- ✅ `ProjectTypeService` (Create)
- ✅ `ProjectTagService` (AddTagToProject, FindProjectTags)
- ✅ `TaskService` (ListByProject, FindByID, Update)

**Tous les tests passent** ✓

## Intégration dans l'application

### Client Database
Le `Client` dans `internal/database/client.go` a été étendu :
```go
type Client struct {
    // ... champs existants ...
    Projects          domain.ProjectRepository
    ProjectTypes      domain.ProjectTypeRepository
    ProjectCategories domain.ProjectCategoryRepository
    ProjectTags       domain.ProjectTagRepository
}
```

### Handler HTTP
Le handler dans `internal/app/app.go` inclut maintenant tous les services :
```go
type handler struct {
    tasks             *services.TaskService
    persons           *services.PersonService
    projects          *services.ProjectService
    projectTypes      *services.ProjectTypeService
    projectCategories *services.ProjectCategoryService
    projectTags       *services.ProjectTagService
    renderer          *view.Renderer
}
```

## Cas d'usage

### Créer un projet
```go
proj := domain.Project{
    Name: "Mon Application Web",
    Description: "Application full-stack",
    TypeID: 1,      // Ex: "Web App"
    CategoryID: 2,  // Ex: "Personnel"
}
created, err := projectService.Create(ctx, proj)
```

### Ajouter une tâche au projet
```go
task, err := taskService.CreateInProject(ctx, "Implémenter l'authentification", projectID)
```

### Ajouter un tag
```go
err := projectTagService.AddTagToProject(ctx, projectID, tagID)
err := projectTagService.AddTagToTask(ctx, taskID, tagID)
```

### Récupérer les tâches d'un projet
```go
tasks, err := taskService.ListByProject(ctx, projectID)
```

## Prochaines étapes recommandées

1. **Templates HTMX** : Créer les templates pour afficher et gérer les projets
2. **Statuts de projet** : Ajouter un statut (En cours, Archivé, Planifié, etc.)
3. **Permissions** : Ajouter le support multi-utilisateur pour les projets
4. **Statistiques** : Dashboard de progression par projet
5. **Historique** : Audit trail des modifications
6. **Webhooks** : Notifications lors de changements importants

## Fichiers modifiés/créés

**Créés:**
- ✅ `internal/domain/project.go`
- ✅ `internal/database/project_db.go`
- ✅ `internal/database/project_type_db.go`
- ✅ `internal/database/project_category_db.go`
- ✅ `internal/database/project_tag_db.go`
- ✅ `internal/services/project_service.go`
- ✅ `internal/services/project_metadata_service.go`
- ✅ `internal/services/project_service_test.go`

**Modifiés:**
- ✅ `internal/domain/task.go`
- ✅ `internal/database/client.go`
- ✅ `internal/database/task_db.go`
- ✅ `internal/services/task_service.go`
- ✅ `internal/services/task_service_test.go`
- ✅ `internal/app/app.go`
- ✅ `db/migrations/001_init.sql`

## Statut de compilation

```
✅ Tous les tests passent
✅ Le code compile sans erreurs
✅ Aucun warning
```

## Notes d'implémentation

- Les valeurs `0` pour les IDs étrangères sont traitées comme NULL en base de données via `NULLIF($n, 0)`
- Toutes les cascades de suppressions sont configurées pour nettoyer automatiquement les données liées
- Les tags utilisent une contrainte UNIQUE sur le nom pour éviter les doublons
- Les associations tag-projet et tag-tâche utilisent des clés composites (project_id, tag_id) et (task_id, tag_id)

