# Spécification Technique : Classification Partagée (Types, Catégories, Tags & Gabarits Dynamiques)

Fiche de référence du module partagé de classification et métadonnées (`internal/shared/classification`).

---

## 1. Objectif Métier et Responsabilités

Le module **Classification** fournit une infrastructure générique et transversale d'organisation, de catégorisation et de qualification de l'ensemble des entités du système Adytum (`tasks`, `projects`, `persons`, `knowledge_entries`, `documents`, `image_galleries`).

### Responsabilités principales :
- **Typage générique (`metadata_types`)** : Qualification conceptuelle ou fonctionnelle orthogonale (ex. *Bug*, *Feature*, *Documentation*, *Projet Interne*).
- **Catégorisation hiérarchique (`metadata_categories`)** : Arborescence de classement avec support de catégories parentes et d'héritage d'attributs (ex. *Informatique > Systèmes d'exploitation > Linux*).
- **Gabarits de métadonnées dynamiques (`category_field_definitions`)** : Définition par catégorie d'un schéma d'attributs personnalisés avec types stricts (`STRING`, `INT`, `FLOAT`, `BOOLEAN`, `SELECT`, `LONG_TEXT`) et contraintes de validation.
- **Étiquetage libre & transverse (`metadata_tags` & `entity_tag_associations`)** : Mots-clés libres associables dynamiquement à n'importe quelle entité du système.
- **Administration fluide via Web & TUI** : Gestion des typologies, de l'arbre de catégories et ordonnancement interactif des champs dynamiques par glisser-déposer / requêtes HTMX.

---

## 2. Schéma SQL Exhaustif

### 2.1 Types de Métadonnées (`metadata_types`)

```sql
CREATE TABLE IF NOT EXISTS metadata_types (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    description TEXT,
    applicable_entity_types TEXT NOT NULL, -- CSV: "tasks,projects,persons,knowledge_entries"
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_metadata_types_name ON metadata_types(name);
```

### 2.2 Catégories Hiérarchiques (`metadata_categories`)

```sql
CREATE TABLE IF NOT EXISTS metadata_categories (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    description TEXT,
    parent_id BIGINT REFERENCES metadata_categories(id) ON DELETE SET NULL,
    applicable_entity_types TEXT NOT NULL, -- CSV: "tasks,projects,persons,knowledge_entries,documents"
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_metadata_categories_parent ON metadata_categories(parent_id);
CREATE INDEX IF NOT EXISTS idx_metadata_categories_name ON metadata_categories(name);
```

### 2.3 Définitions de Champs Dynamiques (`category_field_definitions`)

```sql
CREATE TABLE IF NOT EXISTS category_field_definitions (
    id BIGSERIAL PRIMARY KEY,
    category_id BIGINT NOT NULL REFERENCES metadata_categories(id) ON DELETE CASCADE,
    field_key VARCHAR(50) NOT NULL,
    label VARCHAR(100) NOT NULL,
    field_type VARCHAR(20) NOT NULL, -- 'STRING', 'INT', 'FLOAT', 'BOOLEAN', 'SELECT', 'LONG_TEXT'
    options JSONB DEFAULT '[]'::jsonb, -- Options autorisées pour le type SELECT
    is_required BOOLEAN NOT NULL DEFAULT FALSE,
    display_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_category_field_key UNIQUE(category_id, field_key)
);

CREATE INDEX IF NOT EXISTS idx_category_field_order ON category_field_definitions(category_id, display_order);
```

### 2.4 Tags Génériques (`metadata_tags`)

```sql
CREATE TABLE IF NOT EXISTS metadata_tags (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    description TEXT,
    applicable_entity_types TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_metadata_tags_name ON metadata_tags(name);
```

### 2.5 Associations Génériques d'Entités & Tags (`entity_tag_associations`)

```sql
CREATE TABLE IF NOT EXISTS entity_tag_associations (
    entity_type VARCHAR(64) NOT NULL, -- 'task', 'project', 'person', 'knowledge_entry', 'document'
    entity_id BIGINT NOT NULL,
    tag_id BIGINT NOT NULL REFERENCES metadata_tags(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (entity_type, entity_id, tag_id)
);

CREATE INDEX IF NOT EXISTS idx_entity_tag_lookup ON entity_tag_associations(entity_type, entity_id);
CREATE INDEX IF NOT EXISTS idx_tag_entity_lookup ON entity_tag_associations(tag_id);
```

---

## 3. Contrats de Domaine Go

### 3.1 Entités et Objets-Valeurs (`internal/shared/classification/domain`)

```go
type FieldType string

const (
    FieldTypeString   FieldType = "STRING"
    FieldTypeInt      FieldType = "INT"
    FieldTypeFloat    FieldType = "FLOAT"
    FieldTypeBoolean  FieldType = "BOOLEAN"
    FieldTypeSelect   FieldType = "SELECT"
    FieldTypeLongText FieldType = "LONG_TEXT"
)

type FieldDefinition struct {
    ID           int64     `json:"id"`
    CategoryID   int64     `json:"category_id"`
    FieldKey     string    `json:"field_key"`
    Label        string    `json:"label"`
    FieldType    FieldType `json:"field_type"`
    Options      []string  `json:"options,omitempty"`
    IsRequired   bool      `json:"is_required"`
    DisplayOrder int       `json:"display_order"`
    CreatedAt    time.Time `json:"created_at"`
    UpdatedAt    time.Time `json:"updated_at"`
}

type MetadataType struct {
    ID                    int64     `json:"id"`
    Name                  string    `json:"name"`
    Description           string    `json:"description"`
    ApplicableEntityTypes string    `json:"applicable_entity_types"`
    CreatedAt             time.Time `json:"created_at"`
    UpdatedAt             time.Time `json:"updated_at"`
}

type MetadataCategory struct {
    ID                    int64     `json:"id"`
    Name                  string    `json:"name"`
    Description           string    `json:"description"`
    ParentID              *int64    `json:"parent_id,omitempty"`
    ApplicableEntityTypes string    `json:"applicable_entity_types"`
    CreatedAt             time.Time `json:"created_at"`
    UpdatedAt             time.Time `json:"updated_at"`
}

type MetadataTag struct {
    ID                    int64     `json:"id"`
    Name                  string    `json:"name"`
    Description           string    `json:"description"`
    ApplicableEntityTypes string    `json:"applicable_entity_types"`
    CreatedAt             time.Time `json:"created_at"`
    UpdatedAt             time.Time `json:"updated_at"`
}

type EntityTagAssociation struct {
    EntityType string    `json:"entity_type"`
    EntityID   int64     `json:"entity_id"`
    TagID      int64     `json:"tag_id"`
    CreatedAt  time.Time `json:"created_at"`
}
```

### 3.2 Interfaces des Repositories

```go
type FieldDefinitionRepository interface {
    Create(ctx context.Context, fd *FieldDefinition) error
    Update(ctx context.Context, fd *FieldDefinition) error
    Delete(ctx context.Context, id int64) error
    FindByID(ctx context.Context, id int64) (*FieldDefinition, error)
    ListByCategoryID(ctx context.Context, categoryID int64) ([]FieldDefinition, error)
    Reorder(ctx context.Context, categoryID int64, fieldIDs []int64) error
}

type MetadataCategoryRepository interface {
    List(ctx context.Context) ([]MetadataCategory, error)
    ListForEntity(ctx context.Context, entityType string) ([]MetadataCategory, error)
    Create(ctx context.Context, category MetadataCategory) (MetadataCategory, error)
    FindByID(ctx context.Context, id int64) (MetadataCategory, error)
    Update(ctx context.Context, category MetadataCategory) (MetadataCategory, error)
    Delete(ctx context.Context, id int64) error
}

type MetadataTypeRepository interface {
    List(ctx context.Context) ([]MetadataType, error)
    ListForEntity(ctx context.Context, entityType string) ([]MetadataType, error)
    Create(ctx context.Context, t MetadataType) (MetadataType, error)
    FindByID(ctx context.Context, id int64) (MetadataType, error)
    Update(ctx context.Context, t MetadataType) (MetadataType, error)
    Delete(ctx context.Context, id int64) error
}

type MetadataTagRepository interface {
    List(ctx context.Context) ([]MetadataTag, error)
    ListForEntity(ctx context.Context, entityType string) ([]MetadataTag, error)
    Create(ctx context.Context, tag MetadataTag) (MetadataTag, error)
    FindByID(ctx context.Context, id int64) (MetadataTag, error)
    Update(ctx context.Context, tag MetadataTag) (MetadataTag, error)
    Delete(ctx context.Context, id int64) error
    AddTagToEntity(ctx context.Context, entityType string, entityID, tagID int64) error
    RemoveTagFromEntity(ctx context.Context, entityType string, entityID, tagID int64) error
    FindEntityTags(ctx context.Context, entityType string, entityID int64) ([]MetadataTag, error)
    FindEntitiesWithTag(ctx context.Context, entityType string, tagID int64) ([]int64, error)
}
```

---

## 4. Matrice des Routes HTTP, Endpoints HTMX et Commandes TUI

| Méthode | Route / URL | Type / Fragment HTMX | Rôle et Comportement | Navigation TUI |
| :--- | :--- | :--- | :--- | :--- |
| `GET` | `/metadata/categories` | Page `home` (`metadata-categories`) | Liste toutes les catégories avec arborescence | `[F4] -> Catégories` |
| `GET` | `/metadata/categories/new` | Page `home` (`metadata-categories-new`) | Formulaire de création de catégorie | `n` dans liste catégories |
| `GET` | `/metadata/categories/{id}/edit` | Page `home` (`metadata-categories-edit`) | Formulaire d'édition (nom, description, parent) | `e` ou `Enter` sur catégorie |
| `POST` | `/metadata/categories` | Redirect `303` | Création de la catégorie | Action formulaire modal |
| `POST` | `/metadata/categories/{id}/update` | Redirect `303` | Mise à jour de la catégorie | Action formulaire modal |
| `DELETE` | `/metadata/categories/{id}` | Fragment `metadata-category-list` | Suppression (si sans dépendances) | `d` avec confirmation |
| `GET` | `/metadata/categories/{id}/fields` | Fragment `category-fields-admin` | Panneau HTMX de gestion des champs dynamiques | `f` sur catégorie |
| `POST` | `/metadata/categories/{id}/fields` | Fragment `category-fields-admin` | Ajout d'une définition d'attribut au gabarit | `a` dans vue champs |
| `DELETE` | `/metadata/categories/{id}/fields/{fieldID}` | Fragment `category-fields-admin` | Suppression d'un attribut dynamique | `d` sur champ |
| `POST` | `/metadata/categories/{id}/fields/reorder` | Fragment `category-fields-admin` | Réordonnancement interactif des attributs | `K` / `J` (monter/descendre) |
| `GET` | `/metadata/types` | Page `home` (`metadata-types`) | Liste des types de classification | `[F4] -> Types` |
| `POST` | `/metadata/types` | Redirect `303` | Création d'un type | `n` dans liste types |
| `GET` | `/metadata/tags` | Page `home` (`metadata-tags`) | Référentiel des tags transversaux | `[F4] -> Tags` |
| `POST` | `/metadata/tags` | Redirect `303` | Création d'un tag | `n` dans liste tags |

---

## 5. Règles Métier Strictes et Invariants

1. **Format strict de la clé d'attribut (`field_key`)** :
   - Doit correspondre à l'expression régulière `^[a-zA-Z0-9_]{1,50}$`.
   - Ne doit contenir aucun espace, ponctuation ou caractère accentué.
   - Doit être unique pour une catégorie donnée (`uq_category_field_key`).

2. **Cohérence du type `SELECT`** :
   - Tout attribut défini avec `field_type = 'SELECT'` doit obligatoirement posséder au moins une valeur non vide dans `options`.

3. **Intégrité de l'arborescence hiérarchique** :
   - Une catégorie ne peut pas être son propre parent (`parent_id != id`).
   - La suppression d'une catégorie parente place le `parent_id` des sous-catégories à `NULL` (`ON DELETE SET NULL`), empêchant les orphelins sans perte de données.
   - La suppression d'une catégorie entraîne la purge en cascade de ses définitions d'attributs (`ON DELETE CASCADE` sur `category_field_definitions`).

4. **Filtrage par type d'entité** :
   - Les champs `applicable_entity_types` doivent contenir une liste séparée par virgules parmi les valeurs autorisées (`task`, `project`, `person`, `knowledge_entry`, `document`).
   - Le sélecteur d'interface n'affiche que les types, catégories et tags compatibles avec l'entité en cours d'édition.
