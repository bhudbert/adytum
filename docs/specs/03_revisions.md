# Spécification Technique : Sujets & Cartes de Révision Progressive (Flashcards)

Fiche de référence du module de mémorisation active et révisions (`internal/core/knowledge` - sous-domaine Révisions).

---

## 1. Objectif Métier et Responsabilités

Le module **Révisions** fournit un système d'apprentissage espacé et de mémorisation active basé sur des cartes progressives structurées en 2 ou 3 étapes de révélation.

### Responsabilités principales :
- **Sujets de Révision (`revision_subjects`)** : Regroupement thématique des cartes avec personnalisation chromatique (code hexadécimal de couleur pour badges et interfaces) et suivi du nombre de fiches.
- **Cartes Mémorielles à Révélation Progressive (`revision_cards`)** :
  - Format `TWO_STEPS` (2 étapes) : Question / Concept -> Réponse / Définition.
  - Format `THREE_STEPS` (3 étapes) : Indice / Question -> Démonstration / Exemple -> Règle générale / Conclusion.
- **Moteur de Lecture Interactif Pas à Pas** : Navigation fluide via HTMX au clic ou au clavier (`[→]`, `[Espace]`, `[Enter]`), avec indicateur de progression en temps réel et animation de transition.
- **Interface Web HTMX fluide** : Expérience d'étude interactive dans le navigateur avec révélation progressive par fragments HTMX.
- **Suppression Logique (Soft Delete)** : Préservation de l'historique et des métriques de mémorisation via `deleted_at`.

---

## 2. Schéma SQL Exhaustif

### 2.1 Sujets de Révision (`revision_subjects`)

```sql
CREATE TABLE IF NOT EXISTS revision_subjects (
    id BIGSERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    color VARCHAR(32) NOT NULL DEFAULT '#4f46e5',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE NULL
);

CREATE INDEX IF NOT EXISTS idx_revision_subjects_deleted_at ON revision_subjects(deleted_at);
CREATE INDEX IF NOT EXISTS idx_revision_subjects_created_at ON revision_subjects(created_at DESC);
```

### 2.2 Cartes de Révision (`revision_cards`)

```sql
CREATE TABLE IF NOT EXISTS revision_cards (
    id BIGSERIAL PRIMARY KEY,
    subject_id BIGINT NOT NULL REFERENCES revision_subjects(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    format VARCHAR(20) NOT NULL DEFAULT 'TWO_STEPS', -- 'TWO_STEPS' ou 'THREE_STEPS'
    step1_content TEXT NOT NULL DEFAULT '',
    step2_content TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE NULL
);

CREATE INDEX IF NOT EXISTS idx_revision_cards_subject_id ON revision_cards(subject_id);
CREATE INDEX IF NOT EXISTS idx_revision_cards_deleted_at ON revision_cards(deleted_at);
CREATE INDEX IF NOT EXISTS idx_revision_cards_created_at ON revision_cards(created_at DESC);
```

---

## 3. Contrats de Domaine Go

### 3.1 Structures de Données (`internal/core/knowledge/domain`)

```go
type CardFormat string

const (
    CardFormatTwoSteps   CardFormat = "TWO_STEPS"
    CardFormatThreeSteps CardFormat = "THREE_STEPS"
)

type RevisionSubject struct {
    ID          int64      `json:"id"`
    Title       string     `json:"title"`
    Description string     `json:"description"`
    Color       string     `json:"color"`
    CardCount   int        `json:"card_count,omitempty"`
    CreatedAt   time.Time  `json:"created_at"`
    UpdatedAt   time.Time  `json:"updated_at"`
    DeletedAt   *time.Time `json:"deleted_at,omitempty"`
}

type RevisionCard struct {
    ID           int64      `json:"id"`
    SubjectID    int64      `json:"subject_id"`
    SubjectTitle string     `json:"subject_title,omitempty"`
    Title        string     `json:"title"`
    Format       CardFormat `json:"format"`
    Step1Content string     `json:"step1_content"`
    Step2Content string     `json:"step2_content"`
    CreatedAt    time.Time  `json:"created_at"`
    UpdatedAt    time.Time  `json:"updated_at"`
    DeletedAt    *time.Time `json:"deleted_at,omitempty"`
}
```

### 3.2 Interfaces des Repositories

```go
type RevisionSubjectRepository interface {
    Create(ctx context.Context, subject RevisionSubject) (RevisionSubject, error)
    FindByID(ctx context.Context, id int64) (RevisionSubject, error)
    Update(ctx context.Context, subject RevisionSubject) (RevisionSubject, error)
    Delete(ctx context.Context, id int64) error
    List(ctx context.Context) ([]RevisionSubject, error)
}

type RevisionCardRepository interface {
    Create(ctx context.Context, card RevisionCard) (RevisionCard, error)
    FindByID(ctx context.Context, id int64) (RevisionCard, error)
    Update(ctx context.Context, card RevisionCard) (RevisionCard, error)
    Delete(ctx context.Context, id int64) error
    ListBySubject(ctx context.Context, subjectID int64) ([]RevisionCard, error)
    ListForRevision(ctx context.Context, subjectID int64) ([]RevisionCard, error)
}
```

---

## 4. Matrice des Routes HTTP et Endpoints HTMX

> [!NOTE]
> Les fiches de révision sont désormais rattachées aux **Manuels de Connaissances** (`revision_cards.book_id`, migration `025_revision_cards_book_id.sql`) et accessibles directement depuis **Connaissances** (`/knowledge/books`), le lecteur (`/read`) et le sommaire (`/toc`).

| Méthode | Route / URL | Type / Fragment | Rôle et Comportement |
| :--- | :--- | :--- | :--- |
| `GET` | `/knowledge/books/{bookID}/revisions` | Page `home` (`knowledge-book-revisions`) | Gestionnaire des fiches de révision rattachées au manuel |
| `POST` | `/knowledge/books/{bookID}/revisions/cards` | Redirect `303` | Création d'une fiche de révision pour ce manuel |
| `GET` | `/knowledge/books/{bookID}/revisions/cards/{id}/edit` | Page `home` (`knowledge-book-revisions`) | Formulaire d'édition d'une fiche du manuel |
| `POST` | `/knowledge/books/{bookID}/revisions/cards/{id}/update` | Redirect `303` | Mise à jour de la fiche |
| `DELETE` | `/knowledge/books/{bookID}/revisions/cards/{id}` | Fragment `card-manage` | Suppression logique de la fiche |
| `GET` | `/knowledge/books/{bookID}/revisions/play` | Page `home` (`knowledge-book-revisions-play`) | Démarre la session d'étude sur les fiches du manuel |
| `GET` | `/knowledge/books/{bookID}/revisions/step` | Fragment `card-step` | Transition HTMX révélant l'étape ou la fiche suivante |
| `GET` | `/knowledge/revisions` | *(Legacy)* Page `home` (`revision-hub`) | Ancien hub par sujets conservé pour compatibilité |
| `GET` | `/knowledge/revisions/subjects/new` | Page `home` (`revision-new-subject`) | Formulaire de création de sujet |
| `POST` | `/knowledge/revisions/subjects` | Redirect `303` | Création d'un sujet |
| `GET` | `/knowledge/revisions/subjects/{id}/edit` | Page `home` (`revision-edit-subject`) | Formulaire d'édition du sujet |
| `POST` | `/knowledge/revisions/subjects/{id}/update` | Redirect `303` | Mise à jour du sujet |
| `DELETE` | `/knowledge/revisions/subjects/{id}` | Redirect `303` ou fragment | Soft delete du sujet et de ses cartes |
| `GET` | `/knowledge/revisions/subjects/{id}/cards` | Page `home` (`card-manage`) | Gestionnaire des cartes d'un sujet |
| `POST` | `/knowledge/revisions/subjects/{id}/cards` | Redirect `303` | Création d'une nouvelle carte |
| `GET` | `/knowledge/revisions/cards/{id}/edit` | Page `home` (`card-manage`) | Formulaire de modification d'une carte |
| `POST` | `/knowledge/revisions/cards/{id}/update` | Redirect `303` | Mise à jour de la carte |
| `DELETE` | `/knowledge/revisions/cards/{id}` | Fragment `card-manage` | Suppression logique de la carte |
| `GET` | `/knowledge/revisions/play` | Page `home` (`revision-player`) | Démarre la session d'étude sur le sujet choisi |
| `GET` | `/knowledge/revisions/step` | Fragment `card-step` | Transition HTMX révélant l'étape suivante ou la carte suivante |

---

## 5. Règles Métier Strictes et Invariants

1. **Cycle de Révélation Interactive de la Carte** :
   - **Étape 0** : Seul le titre / l'énoncé de la question est visible. Invite à révéler l'étape 1.
   - **Étape 1** : Révélation de `step1_content`.
     - Si format `TWO_STEPS` : C'est la réponse complète. Le bouton ou le raccourci invite à passer à la carte suivante.
     - Si format `THREE_STEPS` : C'est le palier intermédiaire. L'invite propose d'afficher l'étape finale.
   - **Étape 2** (uniquement pour `THREE_STEPS`) : Révélation de `step2_content`. L'invite propose de passer à la carte suivante (`deckIndex + 1`, `step = 0`).
   - Lorsque `deckIndex >= totalCards`, le lecteur affiche l'écran de synthèse de fin de session (`is_finished = true`).

2. **Validation des contenus selon le format** :
   - `Title` et `Step1Content` sont toujours obligatoires.
   - Si `Format == THREE_STEPS`, `Step2Content` est obligatoire sous peine de rejet (`ErrEmptyStep2Content`).
   - Si `Format == TWO_STEPS`, `Step2Content` est automatiquement nettoyé et réinitialisé à vide.

3. **Soft Delete et Règle d'Exclusion** :
   - Les cartes et sujets dont `deleted_at IS NOT NULL` sont exclus de toutes les requêtes de session de jeu et d'affichage (`ListForRevision`, `ListBySubject`).
   - La suppression d'un sujet applique la date de suppression sur le sujet et cascade logiquement sur l'ensemble de ses cartes associées.
