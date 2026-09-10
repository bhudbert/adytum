# Spécification Technique : Base de Connaissances, Articles & Cours Interactifs

Fiche de référence du module Connaissances et Formations (`internal/core/knowledge`).

---

## 1. Objectif Métier et Responsabilités

Le module **Knowledge** fournit une plateforme unifiée de capitalisation intellectuelle, de documentation technique et d'apprentissage structuré sous forme de cours et chapitres navigables.

### Responsabilités principales :
- **Fiches et Documents de Savoir (`knowledge_entries`)** : Typologies distinctes adaptées au contexte :
  - `SPEC_SHEET` : Fiches techniques descriptives avec attributs personnalisés dynamiques issus de la catégorie.
  - `ARTICLE` : Documents rédigés en Markdown riche (notes, guides, articles de fond).
  - `COURSE` : Cours ou dossiers de formation structurés contenant une table des matières ordonnée de chapitres.
  - `CHAPTER` : Unités pédagogiques ou sections intégrées à un cours parent.
- **Organisation Pédagogique (`course_structures`)** : Assemblage arborescent des cours avec regroupement par sections et séquencement ordonné des chapitres.
- **Lecteur Interactif & Table des Matières (TOC)** : Navigation pas à pas (Chapitre Précédent / Suivant), sommation hiérarchique et suivi de lecture.
- **Rendu Markdown Goldmark Haute Fidélité** : Support complet GitHub Flavored Markdown (GFM), tableaux, task lists, coloration et extensions typographiques.
- **Graphe Relationnel Transverse (`knowledge_links`)** : Maillage bidirectionnel liant les fiches de connaissances entre elles ou à d'autres entités du système (`person`, `project`, `task`).

---

## 2. Schéma SQL Exhaustif

### 2.1 Entrées de Connaissances (`knowledge_entries`)

```sql
CREATE TABLE IF NOT EXISTS knowledge_entries (
    id BIGSERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    category_id BIGINT REFERENCES metadata_categories(id) ON DELETE SET NULL,
    type_id INTEGER REFERENCES metadata_types(id) ON DELETE SET NULL,
    slug VARCHAR(255),
    summary TEXT NOT NULL DEFAULT '',
    content_markdown TEXT NOT NULL DEFAULT '',
    entry_type VARCHAR(50) NOT NULL DEFAULT 'SPEC_SHEET', -- 'SPEC_SHEET', 'ARTICLE', 'COURSE', 'CHAPTER'
    is_published BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_knowledge_entries_slug ON knowledge_entries(slug) WHERE slug IS NOT NULL AND slug != '';
CREATE INDEX IF NOT EXISTS idx_knowledge_entries_category ON knowledge_entries(category_id);
CREATE INDEX IF NOT EXISTS idx_knowledge_entries_type_id ON knowledge_entries(type_id);
CREATE INDEX IF NOT EXISTS idx_knowledge_entries_type ON knowledge_entries(entry_type);
CREATE INDEX IF NOT EXISTS idx_knowledge_entries_published ON knowledge_entries(is_published);
CREATE INDEX IF NOT EXISTS idx_knowledge_entries_created_at ON knowledge_entries(created_at DESC);
```

### 2.2 Structure des Cours et Chapitres (`course_structures`)

```sql
CREATE TABLE IF NOT EXISTS course_structures (
    id BIGSERIAL PRIMARY KEY,
    course_id BIGINT NOT NULL REFERENCES knowledge_entries(id) ON DELETE CASCADE,
    chapter_entry_id BIGINT NOT NULL REFERENCES knowledge_entries(id) ON DELETE CASCADE,
    section_title VARCHAR(150) NOT NULL DEFAULT '',
    chapter_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_course_chapter UNIQUE(course_id, chapter_entry_id)
);

CREATE INDEX IF NOT EXISTS idx_course_chapter_order ON course_structures(course_id, chapter_order);
CREATE INDEX IF NOT EXISTS idx_course_chapter_entry ON course_structures(chapter_entry_id);
```

### 2.3 Valeurs Effectives d'Attributs Dynamiques (`entry_property_values`)

```sql
CREATE TABLE IF NOT EXISTS entry_property_values (
    id BIGSERIAL PRIMARY KEY,
    entry_id BIGINT NOT NULL REFERENCES knowledge_entries(id) ON DELETE CASCADE,
    field_definition_id BIGINT REFERENCES category_field_definitions(id) ON DELETE SET NULL,
    key TEXT NOT NULL,
    value TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_entry_property_values_entry_key UNIQUE (entry_id, key)
);

CREATE INDEX IF NOT EXISTS idx_entry_property_values_entry ON entry_property_values(entry_id);
```

### 2.4 Graphe Universel de Liens Inter-Entités (`knowledge_links`)

```sql
CREATE TABLE IF NOT EXISTS knowledge_links (
    id BIGSERIAL PRIMARY KEY,
    source_id BIGINT NOT NULL REFERENCES knowledge_entries(id) ON DELETE CASCADE,
    target_type VARCHAR(64) NOT NULL DEFAULT 'knowledge_entry', -- 'knowledge_entry', 'person', 'project', 'task'
    target_id BIGINT NOT NULL,
    relation_type VARCHAR(64) NOT NULL, -- 'compatible_with', 'used_by', 'repaired_in', 'author', 'related_to'
    notes TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_knowledge_links_source ON knowledge_links(source_id);
CREATE INDEX IF NOT EXISTS idx_knowledge_links_target ON knowledge_links(target_type, target_id);
```

---

## 3. Contrats de Domaine Go

### 3.1 Entités Métier (`internal/core/knowledge/domain`)

```go
type EntryType string

const (
    EntryTypeSpecSheet EntryType = "SPEC_SHEET"
    EntryTypeArticle   EntryType = "ARTICLE"
    EntryTypeCourse    EntryType = "COURSE"
    EntryTypeChapter   EntryType = "CHAPTER"
)

type KnowledgeEntry struct {
    ID              int64                `json:"id"`
    Title           string               `json:"title"`
    CategoryID      int64                `json:"category_id"`
    TypeID          int64                `json:"type_id"`
    Slug            string               `json:"slug"`
    Summary         string               `json:"summary"`
    ContentMarkdown string               `json:"content_markdown"`
    ContentHTML     template.HTML        `json:"content_html,omitempty"`
    EntryType       EntryType            `json:"entry_type"`
    IsPublished     bool                 `json:"is_published"`
    PropertyValues  []EntryPropertyValue `json:"property_values,omitempty"`
    Links           []KnowledgeLink      `json:"links,omitempty"`
    CreatedAt       time.Time            `json:"created_at"`
    UpdatedAt       time.Time            `json:"updated_at"`

    CategoryName    string               `json:"category_name,omitempty"`
    TypeName        string               `json:"type_name,omitempty"`
}

type CourseChapter struct {
    ID             int64     `json:"id"`
    CourseID       int64     `json:"course_id"`
    ChapterEntryID int64     `json:"chapter_entry_id"`
    SectionTitle   string    `json:"section_title"`
    ChapterOrder   int       `json:"chapter_order"`
    CreatedAt      time.Time `json:"created_at"`
    UpdatedAt      time.Time `json:"updated_at"`
}

type CourseHierarchy struct {
    Course      KnowledgeEntry      `json:"course"`
    Sections    []CourseSection     `json:"sections"`
    AllChapters []CourseChapterItem `json:"all_chapters"`
}

type CourseNavigation struct {
    Course         KnowledgeEntry     `json:"course"`
    CurrentChapter KnowledgeEntry     `json:"current_chapter"`
    PrevChapter    *CourseChapterItem `json:"prev_chapter,omitempty"`
    NextChapter    *CourseChapterItem `json:"next_chapter,omitempty"`
    Sections       []CourseSection    `json:"sections"`
}

type KnowledgeLink struct {
    ID           int64     `json:"id"`
    SourceID     int64     `json:"source_id"`
    TargetType   string    `json:"target_type"`
    TargetID     int64     `json:"target_id"`
    RelationType string    `json:"relation_type"`
    Notes        string    `json:"notes"`
    CreatedAt    time.Time `json:"created_at"`
    TargetTitle  string    `json:"target_title,omitempty"`
}
```

### 3.2 Parser Markdown (`internal/core/knowledge/application/markdown.go`)

Convertit la source Markdown en HTML sécurisé injecté dans les templates via `template.HTML` :
- Extensions activées : `extension.GFM`, `extension.Table`, `extension.Strikethrough`, `extension.Linkify`, `extension.TaskList`, `extension.Typographer`.
- Options : Génération automatique des identifiants de titres (`parser.WithAutoHeadingID()`), retours à la ligne souples (`html.WithHardWraps()`).

### 3.3 Interfaces des Repositories

```go
type KnowledgeEntryRepository interface {
    Create(ctx context.Context, entry *KnowledgeEntry) error
    GetByID(ctx context.Context, id int64) (*KnowledgeEntry, error)
    GetBySlug(ctx context.Context, slug string) (*KnowledgeEntry, error)
    List(ctx context.Context) ([]KnowledgeEntry, error)
    ListByCategory(ctx context.Context, categoryID int64) ([]KnowledgeEntry, error)
    ListByType(ctx context.Context, entryType EntryType) ([]KnowledgeEntry, error)
    ListPublished(ctx context.Context) ([]KnowledgeEntry, error)
    Update(ctx context.Context, entry *KnowledgeEntry) error
    Delete(ctx context.Context, id int64) error
}

type CourseRepository interface {
    AddChapter(ctx context.Context, courseID int64, chapterEntryID int64, sectionTitle string, chapterOrder int) error
    RemoveChapter(ctx context.Context, courseID int64, chapterEntryID int64) error
    UpdateChapterOrder(ctx context.Context, courseID int64, chapterEntryID int64, sectionTitle string, chapterOrder int) error
    ReorderChapters(ctx context.Context, courseID int64, chapterIDs []int64) error
    GetCourseHierarchy(ctx context.Context, courseID int64) (*CourseHierarchy, error)
    GetCourseForChapter(ctx context.Context, chapterID int64) (*KnowledgeEntry, error)
}

type KnowledgeLinkRepository interface {
    Create(ctx context.Context, link *KnowledgeLink) error
    GetByID(ctx context.Context, id int64) (*KnowledgeLink, error)
    ListBySourceID(ctx context.Context, sourceID int64) ([]KnowledgeLink, error)
    ListByTarget(ctx context.Context, targetType string, targetID int64) ([]KnowledgeLink, error)
    Delete(ctx context.Context, id int64) error
    DeleteBySourceID(ctx context.Context, sourceID int64) error
}
```

---

## 4. Matrice des Routes HTTP, Endpoints HTMX et Commandes TUI

| Méthode | Route / URL | Type / Rendu | Rôle et Comportement | Navigation TUI |
| :--- | :--- | :--- | :--- | :--- |
| `GET` | `/knowledge` | Page `home` (`knowledge`) | Accès direct "Notes" (fiches & cours) avec filtres par typologie et catégorie | `[F2] -> Fiches` |
| `GET` | `/knowledge/new` | Page `home` (`knowledge-new`) | Formulaire de rédaction avec choix de la typologie | `n` dans liste |
| `POST` | `/knowledge` | Redirect `303` | Création de la fiche ou du cours | Validation formulaire |
| `GET` | `/knowledge/{id}` | Page `home` (`knowledge-detail`) | Consultation de la fiche avec rendu Markdown et liens | `Enter` sur entrée |
| `GET` | `/knowledge/{id}/edit` | Page `home` (`knowledge-edit`) | Formulaire d'édition de contenu et métadonnées | `e` sur entrée |
| `POST` | `/knowledge/{id}/update`| Redirect `303` | Mise à jour de l'entrée | Validation modal |
| `DELETE` | `/knowledge/{id}` | Fragment `knowledge-list` | Suppression de la fiche | `d` avec confirmation |
| `GET` | `/knowledge/courses/{id}/reader` | Page `home` (`course-reader`) | Lecteur interactif de cours avec navigation de chapitre | `r` sur un cours |
| `GET` | `/knowledge/courses/{id}/toc` | Fragment `course-toc` | Table des matières ordonnée du cours | Volet TOC |
| `POST` | `/knowledge/courses/{id}/chapters` | Fragment `course-toc` | Ajout d'un chapitre dans une section | `a` dans gestion TOC |
| `POST` | `/knowledge/courses/{id}/chapters/reorder` | Fragment `course-toc` | Réordonnancement interactif des chapitres | `K` / `J` |
| `POST` | `/knowledge/{id}/links` | Fragment `knowledge-links` | Ajout d'un lien relationnel vers une cible | `l` sur fiche |
| `DELETE` | `/knowledge/{id}/links/{linkID}` | Fragment `knowledge-links` | Retrait d'un lien | `x` sur lien |
| `GET` | `/nav/secondary/music` | Fragment `secondary-nav-music` | Volet Niveau 2 coulissant Master-Detail (Musique) | `[F2] -> Musique` |
| `GET` | `/demo/music` | Redirect `303` (`/demo/music/guitare`) | Point d'entrée démo navigation Musique | - |
| `GET` | `/demo/music/{topic}` | Fragment `music-topic-detail` ou `home` | Détail d'une rubrique (Guitare, Synthé, Piano, Amplis, Batterie) | - |

---

### 4.1 Système de Navigation Master-Detail (Escamotable & Sections Repliables)

L'IHM Web intègre une navigation structurée à 2 niveaux pour explorer les savoirs et domaines, combinant mode compact et accordéons pliables/dépliables :

- **Niveau 1 (Barre latérale principale)** :
  - **Sections repliables individuelles** : Chaque section du menu principal (`Organisation`, `Notes`, `Documents`, `Pratique`, `Paramètres`) est encapsulée dans un élément `<details class="group">` permettant d'ouvrir et de fermer les sous-menus à la demande, avec animation rotative du chevron (`rotate-180`).
  - **Mode compactable** : La barre peut être réduite à 64px (`w-16`, libellés et chevrons masqués, sous-menus masqués, icônes centrées) via le bouton toggle en en-tête ou le raccourci `Ctrl+B` / `Cmd+B`.
  - **Réouverture intuitive au clic en mode compact** : Si l'utilisateur clique sur une icône de section alors que la barre est compactée, celle-ci se réétend instantanément à sa largeur normale (256px) et déplie automatiquement la section cliquée.
  - L'accès historique à `/knowledge` est libellé **"Notes"** (avec sous-menus `Fiches` et `Révisions (Flashcards)`).
  - L'entrée **"Connaissances"** compacte le Niveau 1 et déploie le tiroir adjacent de Niveau 2.

- **Niveau 2 (Tiroir contextuel coulissant avec accordéon)** :
  - Panneau adjacent de largeur 256px venant s'intercaler entre le menu compacté et la zone de contenu principal.
  - En-tête avec titre "Connaissances", surtitre "Savoirs & Domaines" et bouton de fermeture (rétablit le menu Niveau 1 à sa taille par défaut).
  - **Domaines repliables (Pattern accordéon)** : Dans ce volet, seul le bloc principal du domaine (ex: **"Musique"**) apparaît initialement. Un clic sur l'en-tête de ce bloc déplie la liste complète des rubriques associées :
    * *Guitare* (Cordes)
    * *Synthé* (Analog/FM)
    * *Piano* (Harmonie)
    * *Amplis & Pédales* (Gear)
    * *Batterie / Rythmes* (Rythmique)
  - Chaque rubrique déclenche une requête HTMX `hx-get="/demo/music/{topic}"` ciblant `#main-content` avec mise à jour partielle fluide sans rechargement de page.
  - La touche `Échap`, le bouton croix ou le clic sur une autre section de niveau 1 referme le volet secondaire et réétend la barre principale.

---

## 5. Règles Métier Strictes et Invariants

1. **Génération et Unicité du Slug** :
   - Tout slug doit respecter l'expression régulière `^[a-z0-9]+(?:-[a-z0-9]+)*$`.
   - Si l'utilisateur laisse le champ vide, le système translitère automatiquement le titre (suppression des accents, remplacement des caractères non alphanumériques par des tirets).
   - L'index partiel `WHERE slug IS NOT NULL AND slug != ''` garantit l'unicité globale des URLs permanentes.

2. **Intégrité de la structure des cours** :
   - Une entrée de type `COURSE` ne peut pas être insérée comme chapitre d'un autre cours (évite la récursion infinie).
   - Un chapitre ne peut apparaître qu'une seule fois dans un même cours (`uq_course_chapter UNIQUE(course_id, chapter_entry_id)`).
   - La suppression d'un cours supprime sa structure (`ON DELETE CASCADE` dans `course_structures`), mais conserve les fiches chapitres associées dans `knowledge_entries`.

3. **Graphe relationnel polymorphe** :
   - La colonne `target_type` est contrainte aux valeurs canoniques : `knowledge_entry`, `person`, `project`, `task`.
   - La suppression de la fiche source supprime en cascade ses liens (`ON DELETE CASCADE`).

4. **Valeurs d'attributs de gabarit** :
   - Les clés stockées dans `entry_property_values` doivent correspondre aux `field_key` définies sur la catégorie associée de la fiche.
