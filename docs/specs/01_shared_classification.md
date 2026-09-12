# Spécification Technique : Classification Partagée (Types, Catégories, Tags & Gabarits Dynamiques)

Fiche de référence du module partagé de classification et métadonnées (`internal/shared/classification`).

---

## 1. Objectif Métier et Responsabilités

Le module **Classification** fournit une infrastructure générique et transversale d'organisation, de catégorisation et de qualification de l'ensemble des entités du système Adytum (`tasks`, `projects`, `persons`, `organizations`, `knowledge`, `notes`, `documents`, `agenda`).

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
    parent_id BIGINT REFERENCES metadata_types(id) ON DELETE CASCADE,
    applicable_entity_types TEXT NOT NULL, -- CSV: "tasks,projects,persons,knowledge_entries"
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_metadata_types_parent ON metadata_types(parent_id);
CREATE INDEX IF NOT EXISTS idx_metadata_types_name ON metadata_types(name);
```

### 2.2 Catégories Hiérarchiques (`metadata_categories`)

```sql
CREATE TABLE IF NOT EXISTS metadata_categories (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    description TEXT,
    parent_id BIGINT REFERENCES metadata_categories(id) ON DELETE CASCADE,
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
    ParentID              *string   `json:"parent_id,omitempty"`
    ApplicableEntityTypes string    `json:"applicable_entity_types"`
    CreatedAt             time.Time `json:"created_at"`
    UpdatedAt             time.Time `json:"updated_at"`
}

type MetadataCategory struct {
    ID                    int64     `json:"id"`
    Name                  string    `json:"name"`
    Description           string    `json:"description"`
    ParentID              *string   `json:"parent_id,omitempty"`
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
    ListByParent(ctx context.Context, parentID int64) ([]MetadataCategory, error)
    ListChildren(ctx context.Context, parentID *string, entityType string) ([]MetadataCategory, error)
    Create(ctx context.Context, category MetadataCategory) (MetadataCategory, error)
    FindByID(ctx context.Context, id int64) (MetadataCategory, error)
    Update(ctx context.Context, category MetadataCategory) (MetadataCategory, error)
    Delete(ctx context.Context, id int64) error
}

type MetadataTypeRepository interface {
    List(ctx context.Context) ([]MetadataType, error)
    ListForEntity(ctx context.Context, entityType string) ([]MetadataType, error)
    ListChildren(ctx context.Context, parentID *string, entityType string) ([]MetadataType, error)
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
| `GET` | `/classification/categories/chain` | Fragment `classification-chain-select` | Composant déroulant en cascade (niveaux parents/enfants) | N/A (Web UI) |
| `GET` | `/metadata/categories/eligible-parents` | Fragment `category-parent-select` | Sélection dynamique HTMX des catégories parentes éligibles selon types d'entités | N/A (Web UI) |
| `GET` | `/metadata/categories/{id}/fields` | Fragment `category-fields-admin` | Panneau HTMX de gestion des champs dynamiques | `f` sur catégorie |
| `POST` | `/metadata/categories/{id}/fields` | Fragment `category-fields-admin` | Ajout d'une définition d'attribut au gabarit | `a` dans vue champs |
| `DELETE` | `/metadata/categories/{id}/fields/{fieldID}` | Fragment `category-fields-admin` | Suppression d'un attribut dynamique | `d` sur champ |
| `POST` | `/metadata/categories/{id}/fields/reorder` | Fragment `category-fields-admin` | Réordonnancement interactif des attributs | `K` / `J` (monter/descendre) |
| `GET` | `/metadata/types` | Page `home` (`metadata-types`) | Liste des types de classification | `[F4] -> Types` |
| `GET` | `/metadata/types/new` | Page `home` (`metadata-types-new`) | Formulaire de création de type avec choix parent | `n` dans liste types |
| `GET` | `/metadata/types/{id}/edit` | Page `home` (`metadata-types-edit`) | Formulaire d'édition de type avec choix parent | `e` dans liste types |
| `POST` | `/metadata/types` | Redirect `303` | Création d'un type | `n` dans liste types |
| `POST` | `/metadata/types/{id}/update` | Redirect `303` | Mise à jour d'un type | Action formulaire modal |
| `GET` | `/metadata/types/eligible-parents` | Fragment `type-parent-select` | Sélection dynamique HTMX des types parents éligibles selon types d'entités | N/A (Web UI) |
| `GET` | `/classification/types/chain` | Fragment `classification-chain-select` | Composant déroulant en cascade pour types | N/A (Web UI) |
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

4. **Filtrage et cloisonnement par type d'entité** :
   - Les formulaires d'administration des métadonnées (Types, Catégories, Tags) proposent 8 cases à cocher standardisées correspondant aux modules applicatifs : `tasks` (Tâches), `projects` (Projets), `persons` (Personnes), `organizations` (Organisations), `knowledge` (Connaissances), `notes` (Notes), `documents` (Documents), `agenda` (Agenda).
   - Les valeurs cochées sont enregistrées sous forme de chaîne CSV dans `applicable_entity_types` (ex: `"tasks,knowledge,documents"`).
   - Les requêtes `ListForEntity(ctx, entityType)` dans les repositories SQL (PostgreSQL et SQLite) appliquent un filtre `LIKE` avec normalisation des formes singulier / pluriel (`tasks`/`task`, `projects`/`project`, `persons`/`person`, `organizations`/`organization`/`org`, `knowledge`, `notes`/`note`, `documents`/`document`/`doc`, `agenda`), garantissant une rétrocompatibilité bidirectionnelle totale.
   - Les modules consommateurs (ex: `knowledge`, `organization`, etc.) exploitent `ListForEntity(ctx, ...)` pour cloisonner l'arborescence des catégories, les types de document et les tags disponibles.

5. **Compatibilité stricte des types d'entités pour les parents et prévention des cycles ($E_{enfant} \subseteq E_{parent}$)** :
   - **Règle d'inclusion stricte** : Une entité parente (Catégorie ou Type) doit obligatoirement supporter au minimum l'intégralité des types d'entités applicables à l'élément enfant. Par exemple, une Catégorie ou un Type lié à `projects` ne peut avoir pour parent une entité liée uniquement à `knowledge`.
   - **Normalisation singulier / pluriel** : La vérification s'appuie sur `AreEntityTypesCompatible(childTypes, parentTypes)` qui résout les alias (`task`/`tasks`, `project`/`projects`, `person`/`persons`, `organization`/`organizations`, `note`/`notes`, `document`/`documents`, `agenda`/`timeblock`).
   - **Détection des cycles** : L'élément courant ainsi que tous ses descendants dans l'arborescence sont strictement exclus de la liste des parents éligibles via `ListEligibleParents(ctx, currentID, childEntityTypes)`.
   - **Validation au niveau des mutations (Création & Modification)** : Les handlers backend `CreateMetadataCategory`, `UpdateMetadataCategory`, `CreateMetadataType`, `UpdateMetadataType` valident formellement l'éligibilité du `parent_id` soumis. Toute tentative d'associer un parent incompatible ou cyclique est rejetée avec une réponse HTTP `422 Unprocessable Entity`.
   - **Interactivité dynamique HTMX** :
     - Les formulaires d'ajout et d'édition intègrent un sélecteur `<select name="parent_id">`.
     - Lorsque l'utilisateur coche ou décoche une case parmi les `applicable_entity_types`, un trigger HTMX déclenche immédiatement un appel `GET /metadata/categories/eligible-parents` (ou `/metadata/types/eligible-parents`) avec `hx-include="closest form"` et `hx-target="#parent-category-select-container"` (ou `#parent-type-select-container`) pour actualiser en direct les options de parents éligibles sans rechargement de page.
   - **Rendu visuel dans les listes** : Les vues tabulaires (`/metadata/categories` et `/metadata/types`) affichent pour chaque élément possédant un parent un badge visuel distinctif : `↳ {ParentName}`.
