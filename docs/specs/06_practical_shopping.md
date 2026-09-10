# Spécification Technique : Module Pratique & Liste de Courses (Shopping)

Fiche de référence du module Pratique et gestion des courses du quotidien (`internal/core/practical`).

---

## 1. Objectif Métier et Responsabilités

Le module **Pratique / Courses** fournit une gestion ergonomique, prédictive et sans friction des listes d'achats alimentaires et matériels du quotidien, optimisée pour une utilisation sur mobile, desktop et terminaux TUI nomades.

### Responsabilités principales :
- **Catalogue Personnel d'Articles (`shopping_items`)** : Référentiel apprenant stockant les habitudes d'achat de l'utilisateur avec catégorisation par défaut (ex. *Rayon Frais*, *Fruits & Légumes*, *Entretien*, *Divers*).
- **Saisie Prédictive Réactive (`<datalist>`)** : Autocomplétion native HTML5 au fil de la frappe sans composant JavaScript lourd. Si un article n'existe pas dans le catalogue, il est automatiquement enregistré lors de son premier ajout.
- **Sessions de Courses Découplées (`shopping_runs` & `shopping_run_items`)** : Distinction entre la session active en cours (`status = 'PENDING'`) et l'historique des sessions archivées (`status = 'COMPLETED'`).
- **Validation Intelligente avec Report Automatique** : À la clôture d'une session, les articles cochés sont validés avec horodatage d'achat, tandis que tous les articles non cochés (non trouvés ou reportés) sont **automatiquement transférés** dans la nouvelle session active.
- **Parité Web HTMX & Bubble Tea TUI** : Coche rapide des articles d'un clic ou d'une touche (`[Space]`), gestion de la quantité et consultation de l'historique des sessions passées.

---

## 2. Schéma SQL Exhaustif

### 2.1 Référentiel Personnel des Articles (`shopping_items`)

```sql
CREATE TABLE IF NOT EXISTS shopping_items (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    default_category VARCHAR(100) NOT NULL DEFAULT 'Divers',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_shopping_items_name_lower ON shopping_items (LOWER(TRIM(name)));
```

### 2.2 Sessions de Courses (`shopping_runs`)

```sql
CREATE TABLE IF NOT EXISTS shopping_runs (
    id SERIAL PRIMARY KEY,
    status VARCHAR(20) NOT NULL DEFAULT 'PENDING', -- 'PENDING' ou 'COMPLETED'
    completed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_shopping_runs_status ON shopping_runs (status);
CREATE INDEX IF NOT EXISTS idx_shopping_runs_completed ON shopping_runs (completed_at DESC);
```

### 2.3 Articles d'une Session de Courses (`shopping_run_items`)

```sql
CREATE TABLE IF NOT EXISTS shopping_run_items (
    id SERIAL PRIMARY KEY,
    run_id INTEGER NOT NULL REFERENCES shopping_runs(id) ON DELETE CASCADE,
    item_id INTEGER NOT NULL REFERENCES shopping_items(id) ON DELETE CASCADE,
    item_name VARCHAR(255) NOT NULL,
    category VARCHAR(100) NOT NULL DEFAULT 'Divers',
    quantity INTEGER NOT NULL DEFAULT 1,
    notes TEXT NOT NULL DEFAULT '',
    is_checked BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_shopping_run_items_run_id ON shopping_run_items (run_id);
CREATE INDEX IF NOT EXISTS idx_shopping_run_items_item_id ON shopping_run_items (item_id);
CREATE INDEX IF NOT EXISTS idx_shopping_run_items_checked ON shopping_run_items (run_id, is_checked);
```

---

## 3. Contrats de Domaine Go

### 3.1 Structures Métier (`internal/core/practical/domain`)

```go
const (
    StatusPending   = "PENDING"
    StatusCompleted = "COMPLETED"
)

type ShoppingItem struct {
    ID              int64     `json:"id"`
    Name            string    `json:"name"`
    DefaultCategory string    `json:"default_category"`
    CreatedAt       time.Time `json:"created_at"`
    UpdatedAt       time.Time `json:"updated_at"`
}

type ShoppingRun struct {
    ID          int64             `json:"id"`
    Status      string            `json:"status"`
    CompletedAt *time.Time        `json:"completed_at,omitempty"`
    CreatedAt   time.Time         `json:"created_at"`
    UpdatedAt   time.Time         `json:"updated_at"`
    Items       []ShoppingRunItem `json:"items"`
}

type ShoppingRunItem struct {
    ID        int64     `json:"id"`
    RunID     int64     `json:"run_id"`
    ItemID    int64     `json:"item_id"`
    ItemName  string    `json:"item_name"`
    Category  string    `json:"category"`
    Quantity  int       `json:"quantity"`
    Notes     string    `json:"notes"`
    IsChecked bool      `json:"is_checked"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}
```

### 3.2 Interfaces des Repositories

```go
type ShoppingRepository interface {
    GetOrCreateItem(ctx context.Context, name, defaultCategory string) (*ShoppingItem, error)
    ListItems(ctx context.Context) ([]ShoppingItem, error)

    GetOrCreateActiveRun(ctx context.Context) (*ShoppingRun, error)
    AddItemToActiveRun(ctx context.Context, item *ShoppingRunItem) (*ShoppingRunItem, error)
    ToggleRunItem(ctx context.Context, runItemID int64) (*ShoppingRunItem, error)
    RemoveRunItem(ctx context.Context, runItemID int64) error
    CompleteActiveRun(ctx context.Context) (*ShoppingRun, error)

    ListCompletedRuns(ctx context.Context) ([]ShoppingRun, error)
    GetRunByID(ctx context.Context, id int64) (*ShoppingRun, error)
}
```

---

## 4. Matrice des Routes HTTP, Endpoints HTMX et Commandes TUI

| Méthode | Route / URL | Type / Fragment | Rôle et Comportement | Navigation TUI |
| :--- | :--- | :--- | :--- | :--- |
| `GET` | `/shopping` | Page `home` (`shopping-active`) | Session active de courses avec saisie prédictive | `[F3] -> Courses` |
| `POST` | `/shopping/items` | Fragment `shopping-list` | Ajoute un produit (crée l'item au catalogue si nouveau) | `a` dans session active |
| `POST` | `/shopping/items/{id}/toggle` | Fragment `shopping-list` | Coche / décoche l'article instantanément | `[Space]` sur l'article |
| `DELETE` | `/shopping/items/{id}` | Fragment `shopping-list` | Supprime un article de la session en cours | `d` sur l'article |
| `POST` | `/shopping/complete` | Redirect `303` | Valide la session et reporte les non cochés | `c` (Clôturer) |
| `GET` | `/shopping/history` | Page `home` (`shopping-history`) | Historique chronologique des sessions passées | `h` (Historique) |
| `GET` | `/shopping/history/{id}` | Page `home` (`shopping-run-detail`)| Consultation du détail d'une session clôturée | `Enter` sur historique |

---

## 5. Règles Métier Strictes et Invariants

1. **Unicité Insensible à la Casse dans le Catalogue** :
   - L'index unique `idx_shopping_items_name_lower` sur `LOWER(TRIM(name))` empêche les doublons lexicaux (ex. "Lait", "lait", " LAIT " pointent vers le même `shopping_items.id`).

2. **Règle de Clôture et de Report Automatique** :
   - Une seule session peut avoir `status = 'PENDING'` à la fois.
   - Lors de l'appel à `CompleteActiveRun` :
     1. La session active passe à `status = 'COMPLETED'` avec `completed_at = NOW()`.
     2. Une nouvelle session `PENDING` est immédiatement créée.
     3. Tous les `shopping_run_items` de l'ancienne session ayant `is_checked = FALSE` sont réinsérés à l'identique dans la nouvelle session `PENDING` avec `is_checked = FALSE`.
     4. Les articles cochés (`is_checked = TRUE`) restent figés dans la session clôturée pour consultation historique.

3. **Validation de la Quantité** :
   - La quantité minimale autorisée est `1`. Toute valeur inférieure ou égale à 0 est normalisée à `1`.
