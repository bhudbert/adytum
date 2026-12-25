# Spécification Technique : Connaissances Structurées (Manuels, Chapitres, Pages & Lecteur Markdown)

Fiche de référence du module de gestion des connaissances structurées et manuels documentaires (`internal/core/knowledge`).

---

## 1. Objectif Métier et Responsabilités

Le module **Knowledge** fournit une plateforme d'organisation du savoir structuré sous forme de livres ou manuels complets articulés en chapitres et sous-pages.

### Responsabilités principales :
- **Modèle Hiérarchique Documentaire** : Organisation multi-niveaux à profondeur libre :
  - `BOOK` : Domaine / Manuel ou ouvrage de référence rattaché à une catégorie thématique (`metadata_categories`). Son titre est modifiable en place (inline HTMX).
  - `CHAPTER` : Chapitre racine ou sous-chapitre (imbrication récursive à profondeur libre via `parent_id`) contenu dans un livre ou dans un chapitre parent.
  - `PAGE` : Feuille de contenu rédigée en Markdown GitHub Flavored (GFM), rattachée à un chapitre ou sous-chapitre.
- **Navigation Contextuelle à 2 Niveaux (Drawer)** : Volet latéral escamotable structuré en accordéons repliables selon l'arborescence des catégories (Domaine > Sujet > Sous-sujet via `parent_id`) affichant la liste des manuels disponibles.
- **Lecteur Markdown Séquentiel (Reader View)** :
  - Sommaire latéral dynamique (TOC) dépliable/indenté affichant l'arborescence complète des chapitres, sous-chapitres et pages avec mise en surbrillance de la page active.
  - Pagination séquentielle (liens Page précédente / Page suivante calculés selon le parcours préfixe DFS trié par `display_order ASC` à chaque niveau).
  - Rendu HTML enrichi via le parseur Goldmark GFM.
- **Gestion et Réordonnancement de la TOC** : Écran d'administration permettant l'édition inline du titre du domaine (`✎`), l'ajout interactif de chapitres, sous-chapitres (`+ Sous-chapitre`) et pages, ainsi que le réordonnancement en direct par niveau (Drag & Drop SortableJS `⠿` et flèches `↑`/`↓` HTMX).
- **Persistance Duale & Synchronisation** : Identifiants UUID v4 uniques pour les entrées, compatibilité totale PostgreSQL / SQLite et synchronisation bidirectionnelle Last-Write-Wins.

---

## 2. Schéma SQL Exhaustif

### 2.0 Domaines et Sous-domaines de Connaissances (`knowledge_domains`)

Les domaines de connaissances sont autonomes (`024_knowledge_domains.sql` et `026_knowledge_domains_hierarchy_icon.sql`) et supportent **3 niveaux hiérarchiques** via `parent_id` (Niveau 0 : barre centrée de gros boutons filtrants en haut du hub avec panneau de gestion dédié ; Niveau 1 : cartes/blocs numérotés `1.`, `2.`, ... dans le scope du domaine niveau 0 ; Niveau 2 : sous-domaines imbriqués numérotés `1.1`, `1.2`, ... en accordéon exclusif). L'ordre (`display_order`) est attribué automatiquement à la création et modifiable par **Drag & Drop** (SortableJS via `POST /knowledge/domains/reorder`) aux 3 niveaux, y compris le déplacement d'un sous-domaine vers un autre domaine. Chaque domaine dispose d'une couleur de bulle (`color`), d'une icône SVG monochrome (`icon`) et de sa teinte (`icon_tone`). La vue d'accueil (`/knowledge/books`) utilise la largeur étendue (`wide-layout`, `data-layout-width="90%"`).

```sql
CREATE TABLE IF NOT EXISTS knowledge_domains (
    id TEXT PRIMARY KEY, -- UUID v4
    parent_id TEXT REFERENCES knowledge_domains(id) ON DELETE SET NULL, -- Domaine parent (1 niveau de sous-domaine)
    title TEXT NOT NULL,
    slug VARCHAR(255) NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    color VARCHAR(32) NOT NULL DEFAULT '#4f46e5',
    icon VARCHAR(32) NOT NULL DEFAULT '',
    icon_tone VARCHAR(16) NOT NULL DEFAULT 'light', -- 'light' (#f8fafc) ou 'dark' (#0f172a)
    display_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_knowledge_domains_parent ON knowledge_domains(parent_id);
CREATE INDEX IF NOT EXISTS idx_knowledge_domains_order ON knowledge_domains(display_order, title);
CREATE INDEX IF NOT EXISTS idx_knowledge_domains_deleted_at ON knowledge_domains(deleted_at);
```

### 2.1 Entrées de Connaissances Structurées (`knowledge_entries`)

```sql
CREATE TABLE IF NOT EXISTS knowledge_entries (
    id TEXT PRIMARY KEY, -- UUID v4
    category_id BIGINT REFERENCES metadata_categories(id) ON DELETE SET NULL,
    type_id BIGINT REFERENCES metadata_types(id) ON DELETE SET NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'DRAFT', -- 'DRAFT', 'REVIEW', 'COMPLETED'
    title TEXT NOT NULL,
    slug VARCHAR(255),
    summary TEXT NOT NULL DEFAULT '',
    content_markdown TEXT NOT NULL DEFAULT '',
    entry_type VARCHAR(32) NOT NULL DEFAULT 'PAGE', -- 'BOOK', 'CHAPTER', 'PAGE'
    is_published BOOLEAN NOT NULL DEFAULT FALSE,
    display_order INT NOT NULL DEFAULT 0, -- Classement Drag & Drop des notebooks (notes) dans un domaine (`POST /knowledge/books/reorder`)
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_knowledge_entries_category ON knowledge_entries(category_id);
CREATE INDEX IF NOT EXISTS idx_knowledge_entries_type_id ON knowledge_entries(type_id);
CREATE INDEX IF NOT EXISTS idx_knowledge_entries_status ON knowledge_entries(status);
CREATE INDEX IF NOT EXISTS idx_knowledge_entries_type ON knowledge_entries(entry_type);
CREATE INDEX IF NOT EXISTS idx_knowledge_entries_slug ON knowledge_entries(slug);
```

### 2.2 Table des Matières et Hiérarchies (`knowledge_hierarchies`)

```sql
CREATE TABLE IF NOT EXISTS knowledge_hierarchies (
    id BIGSERIAL PRIMARY KEY, -- INTEGER PRIMARY KEY AUTOINCREMENT sous SQLite
    parent_entry_id TEXT NOT NULL REFERENCES knowledge_entries(id) ON DELETE CASCADE,
    parent_id TEXT REFERENCES knowledge_entries(id) ON DELETE CASCADE, -- NULL ou ID du chapitre parent (imbrication de sous-chapitres)
    child_entry_id TEXT NOT NULL REFERENCES knowledge_entries(id) ON DELETE CASCADE,
    display_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_knowledge_hierarchy UNIQUE (parent_entry_id, child_entry_id)
);

CREATE INDEX IF NOT EXISTS idx_knowledge_hierarchies_parent_order ON knowledge_hierarchies(parent_entry_id, display_order);
CREATE INDEX IF NOT EXISTS idx_knowledge_hierarchies_course_parent_order ON knowledge_hierarchies(parent_entry_id, parent_id, display_order);
CREATE INDEX IF NOT EXISTS idx_knowledge_hierarchies_child ON knowledge_hierarchies(child_entry_id);
```

### 2.3 Tags Transversaux (`knowledge_entry_tags`)

```sql
CREATE TABLE IF NOT EXISTS knowledge_entry_tags (
    entry_id TEXT NOT NULL REFERENCES knowledge_entries(id) ON DELETE CASCADE,
    tag_id BIGINT NOT NULL REFERENCES metadata_tags(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (entry_id, tag_id)
);

CREATE INDEX IF NOT EXISTS idx_knowledge_entry_tags_tag ON knowledge_entry_tags(tag_id);
```

---

## 3. Contrats de Domaine Go (`internal/core/knowledge/domain`)

### 3.1 Types Métier
```go
type EntryType string

const (
    EntryTypeBook    EntryType = "BOOK"
    EntryTypeChapter EntryType = "CHAPTER"
    EntryTypePage    EntryType = "PAGE"
)

type EntryStatus string

const (
    StatusDraft     EntryStatus = "DRAFT"
    StatusReview    EntryStatus = "REVIEW"
    StatusCompleted EntryStatus = "COMPLETED"
)

type KnowledgeEntry struct {
    ID              string      `json:"id"`
    CategoryID      int64       `json:"category_id"`
    TypeID          *int64      `json:"type_id,omitempty"`
    Status          EntryStatus `json:"status"`
    Title           string      `json:"title"`
    Slug            string      `json:"slug"`
    Summary         string      `json:"summary"`
    ContentMarkdown string      `json:"content_markdown"`
    EntryType       EntryType   `json:"entry_type"`
    IsPublished     bool        `json:"is_published"`
    CreatedAt       time.Time   `json:"created_at"`
    UpdatedAt       time.Time   `json:"updated_at"`
    DeletedAt       *time.Time  `json:"deleted_at,omitempty"`

    // Métadonnées enrichies (jointures / projection)
    TypeName        string      `json:"type_name,omitempty"`
    TagIDs          []int64     `json:"tag_ids,omitempty"`
    TagNames        []string    `json:"tag_names,omitempty"`
}

type EntryFilter struct {
    CategoryID  *int64
    TypeID      *int64
    TagID       *int64
    Status      *EntryStatus
    EntryType   *EntryType
    IsPublished *bool
}

type TOCNode struct {
    Entry        KnowledgeEntry   `json:"entry"`
    ParentID     *string          `json:"parent_id,omitempty"`
    Children     []TOCNode        `json:"children,omitempty"`
    SubChapters  []TOCNode        `json:"sub_chapters,omitempty"`
    Pages        []KnowledgeEntry `json:"pages,omitempty"`
    Number       string           `json:"number,omitempty"`
    Depth        int              `json:"depth,omitempty"`
    IsFirst      bool             `json:"is_first,omitempty"`
    IsLast       bool             `json:"is_last,omitempty"`
    EffectivePID string           `json:"effective_pid,omitempty"`
    BookID       string           `json:"book_id,omitempty"`
}

type ChapterNode = TOCNode

type TableOfContents struct {
    Book     KnowledgeEntry   `json:"book"`
    Nodes    []TOCNode        `json:"nodes"`
    FlatList []KnowledgeEntry `json:"flat_list,omitempty"`
}

type PageNavigation struct {
    CurrentPage KnowledgeEntry  `json:"current_page"`
    PrevPage    *KnowledgeEntry `json:"prev_page,omitempty"`
    NextPage    *KnowledgeEntry `json:"next_page,omitempty"`
    TOC         TableOfContents `json:"toc"`
}

type MoveNodeRequest struct {
    CourseID          string   `json:"course_id"`
    MovedItemID       string   `json:"moved_item_id"`
    ItemType          string   `json:"item_type"`               // "CHAPTER" ou "PAGE"
    NewParentID       *string  `json:"new_parent_id,omitempty"` // nil si chapitre déplacé à la racine du cours
    OrderedSiblingIDs []string `json:"ordered_sibling_ids"`
}
```

### 3.2 Ports de Sortie (Repository Interfaces)
```go
type KnowledgeEntryRepository interface {
    Create(ctx context.Context, entry *KnowledgeEntry) error
    GetByID(ctx context.Context, id string) (*KnowledgeEntry, error)
    GetBySlug(ctx context.Context, slug string) (*KnowledgeEntry, error)
    Update(ctx context.Context, entry *KnowledgeEntry) error
    Delete(ctx context.Context, id string) error
    ListBooksByCategory(ctx context.Context, categoryID int64) ([]KnowledgeEntry, error)
    ListAllBooks(ctx context.Context) ([]KnowledgeEntry, error)
    ListAll(ctx context.Context) ([]KnowledgeEntry, error)
    ListFiltered(ctx context.Context, filter EntryFilter) ([]KnowledgeEntry, error)
    GetEntryTags(ctx context.Context, entryID string) ([]int64, error)
    SetEntryTags(ctx context.Context, entryID string, tagIDs []int64) error
}

type KnowledgeHierarchyRepository interface {
    AddChild(ctx context.Context, parentID, childID string, displayOrder int) error
    RemoveChild(ctx context.Context, parentID, childID string) error
    GetChildren(ctx context.Context, parentID string) ([]KnowledgeHierarchy, error)
    GetChildrenEntries(ctx context.Context, parentID string) ([]KnowledgeEntry, error)
    UpdateOrder(ctx context.Context, parentID, childID string, displayOrder int) error
    ReorderChildren(ctx context.Context, parentID string, orderedIDs []string) error
    MoveAndReorderNode(ctx context.Context, targetParentID, movedItemID string, orderedSiblingIDs []string) error
    GetParent(ctx context.Context, childID string) (*KnowledgeHierarchy, error)
    GetBookIDForEntry(ctx context.Context, entryID string) (string, error)
}
```

---

## 4. Couche Application (`internal/core/knowledge/application`)

Le service applicatif `KnowledgeService` expose les fonctionnalités transverses :
- `CreateBook(ctx, title, summary, categoryID)` : Instancie un `BOOK` (statut `DRAFT` par défaut).
- `CreateBookWithOptions(ctx, title, summary, categoryID, typeID, status, tagIDs)` : Crée un livre avec type de document, statut de maturité et tags transversaux.
- `UpdateDomain(ctx, id, newTitle)` : Met à jour le titre et le slug d'un domaine / manuel racine (`BOOK`) ou d'une catégorie (`metadata_categories`).
- `CreateChapter(ctx, parentID, title)` / `CreateSubChapter(ctx, bookID, parentChapterID, title)` : Crée un `CHAPTER` (chapitre racine sous un manuel ou sous-chapitre sous un chapitre existant à profondeur libre) et l'ajoute avec un `display_order` séquentiel automatique.
- `CreatePage(ctx, chapterID, title, markdown)` : Crée une `PAGE` (statut `DRAFT` par défaut) et la rattache au chapitre ou sous-chapitre parent.
- `CreatePageWithOptions(ctx, chapterID, title, markdown, typeID, status, tagIDs)` : Crée une page avec classification multidimensionnelle.
- `GetTableOfContents(ctx, bookID)` : Construit récursivement l'arborescence complète multi-niveaux (chapitres, sous-chapitres `SubChapters` et pages `Pages`, numérotation hiérarchique `1`, `1.1`, `1.1.1`) triée par `display_order ASC` à chaque niveau, ainsi que la liste aplatie en parcours préfixe DFS (`FlatList`).
- `GetPageNavigation(ctx, bookID, pageID)` : Calcule la page courante, son contenu, ses badges (type, statut, tags) et les liens séquentiels `PrevPage` et `NextPage` basés sur le parcours préfixe DFS.
- `ReorderChildren(ctx, parentID, orderedIDs)` : Met à jour atomiquement dans une transaction SQL (PostgreSQL / SQLite) les `display_order` (`1..N`) des éléments partageant le même `parentID` (chapitres racines, sous-chapitres d'un chapitre ou pages d'un chapitre).
- `MoveAndReorderNode(ctx, req)` : Déplace un chapitre, sous-chapitre ou une page vers un autre conteneur/niveau (`NewParentID` ou racine si `nil`) et met à jour atomiquement `parent_id` ainsi que `display_order` (`0, 1, 2...`) pour `OrderedSiblingIDs`, avec prévention stricte des cycles (interdiction de déplacer un chapitre dans lui-même ou dans l'un de ses descendants).
- `MoveItem(ctx, parentID, itemID, direction)` : Déplace un chapitre, sous-chapitre ou une page d'un cran vers le haut (`up`) ou vers le bas (`down`) parmi les éléments de même nature partageant le même `parentID`, et normalise les `display_order`.
- `RenderMarkdown(rawMarkdown)` : Rendu HTML sécurisé via le moteur Goldmark GFM.
- `GetEntryTags(ctx, entryID)` / `SetEntryTags(ctx, entryID, tagIDs)` : Gestion des tags associés.
- `ListFiltered(ctx, filter)` : Recherche multicritère selon catégorie, type, tag et statut.

---

## 5. Points d'Accès Web & Intégration HTMX

| Méthode | Route | Description | Rendu / Réponse |
| :--- | :--- | :--- | :--- |
| `GET` | `/knowledge/books` | Page d'accueil des Connaissances : grille de cartes par domaine autonome (`knowledge_domains`) avec pastille couleur, actions ✎/🗑, liste cliquable des manuels et création | Page complète `home` (`Page: "knowledge-hub"`) ou fragment `knowledge-hub` |
| `GET` | `/knowledge/domains/new` | Formulaire de création d'un domaine de connaissances (titre, description, couleur) | Page complète `home` (`Page: "knowledge-domain-form"`) |
| `POST` | `/knowledge/domains` | Création d'un domaine autonome | Redirection `303 /knowledge/books` |
| `GET` | `/knowledge/domains/{id}/edit` | Formulaire d'édition d'un domaine autonome (`knowledge-domain-form`) ou édition inline du titre d'un manuel racine (`knowledge-domain-edit`) | Page `home` ou fragment HTML |
| `POST` | `/knowledge/domains/{id}/update` | Mise à jour d'un domaine autonome (titre, description, couleur) ou du titre d'un manuel racine | Redirection `303 /knowledge/books` ou fragment HTML |
| `DELETE` | `/knowledge/domains/{id}` | Soft delete en cascade d'un domaine autonome et de tous ses manuels, chapitres, pages et fiches de révision associés | Fragment `knowledge-hub` (HTMX) ou redirection `303` |
| `GET` | `/knowledge/domains/{id}/header` | Annulation de l'édition inline du titre d'un manuel racine | Fragment HTML `knowledge-domain-header` |
| `PUT` | `/knowledge/domains/{id}` | Sauvegarde inline du nouveau titre d'un manuel racine (et mise à jour du slug) | Fragment HTML `knowledge-domain-header` mis à jour |
| `GET` | `/knowledge/books/{bookID}/read` | Lecteur de manuel (ouvre la première page disponible en parcours DFS) | Page complète ou partial `knowledge-reader-content` |
| `GET` | `/knowledge/books/{bookID}/read/{pageID}` | Lecteur Markdown de la page spécifique avec TOC arborescente dépliable, badges (type, statut, tags) et pagination | Page complète ou partial `knowledge-reader-content` |
| `GET` | `/knowledge/books/{bookID}/toc` | Écran de gestion et d'organisation du sommaire arborescent du manuel (chapitres, sous-chapitres et pages) | Page complète ou partial `knowledge-toc-manage-content` |
| `GET` | `/knowledge/books/{bookID}/revisions` | Gestionnaire des fiches de révision (flashcards) directement rattachées au manuel `{bookID}` | Page complète `home` (`knowledge-book-revisions`) ou fragment `card-manage` |
| `POST` | `/knowledge/books/{bookID}/revisions/cards` | Création d'une fiche de révision rattachée au manuel `{bookID}` | Redirection `303 /knowledge/books/{bookID}/revisions` |
| `GET` / `POST` / `DELETE` | `/knowledge/books/{bookID}/revisions/cards/{id}` | Édition (`.../edit`, `.../update`) et suppression HTMX d'une fiche du manuel | Page `home` / fragment `card-manage` |
| `GET` | `/knowledge/books/{bookID}/revisions/play` & `.../step` | Session d'étude interactive (2 ou 3 étapes) des fiches du manuel avec retour direct au manuel | Page `home` (`revision-player`) / fragment `card-step` |
| `PUT` / `POST` | `/knowledge/courses/{course_id}/reorder` | Réordonnancement interactif des chapitres racines (`parent_id = course_id`), des sous-chapitres ou des pages d'un chapitre (`parent_id = chapter_id`) via `item_ids[]` (drag-and-drop SortableJS `⠿`) ou `item_id` + `direction` (`up`/`down` HTMX) | Fragment HTML actualisé `knowledge-toc-tree` + mise à jour OOB `#reader-pagination` (liens Précédent/Suivant) |
| `PUT` / `POST` | `/knowledge/courses/{course_id}/tree/move` | Déplacement et réordonnancement cross-conteneur (reparentage de chapitres/sous-chapitres entre niveaux et déplacement de pages entre chapitres via SortableJS `group: chapters/pages`) avec `moved_item_id`, `item_type`, `new_parent_id`, `ordered_sibling_ids[]` | Fragment HTML complet `#course-toc-tree` (`knowledge-toc-tree`) + mise à jour OOB `#reader-pagination` |
| `PUT` / `POST` | `/knowledge/books/{bookID}/reorder` | Alias de réordonnancement interactif des chapitres, sous-chapitres ou pages sous un parent | Fragment HTML actualisé `knowledge-toc-tree` + mise à jour OOB `#reader-pagination` |
| `POST` | `/knowledge/books` | Création d'un nouveau livre / manuel avec type, statut et tags optionnels | Redirection `303 /knowledge/books/{id}/read` |
| `POST` | `/knowledge/books/{bookID}/chapters` | Ajout d'un chapitre racine ou d'un sous-chapitre (si `parent_id` fourni) | Fragment `knowledge-toc-tree` ou redirection |
| `POST` | `/knowledge/chapters/{parentID}/subchapters` | Ajout d'un sous-chapitre rattaché au chapitre `{parentID}` (profondeur libre) | Fragment `knowledge-toc-tree` ou redirection |
| `POST` | `/knowledge/chapters/{parentID}/pages`| Ajout d'une page sous un chapitre ou sous-chapitre | Redirection vers le lecteur de la nouvelle page |
| `GET` | `/knowledge/pages/{id}/edit` | Formulaire d'édition du titre, Markdown, type de document, statut et tags transversaux | Fragment `knowledge-page-edit` ou page complète `home` (`Page: "knowledge-page-edit"`) |
| `POST` | `/knowledge/pages/{id}/update` | Enregistrement des modifications d'une page (inclus type, statut, tags) | Redirection vers le lecteur de la page |
| `DELETE`| `/knowledge/entries/{id}` | Suppression d'un livre, chapitre, sous-chapitre ou page | Redirection vers le sommaire ou la racine |

### 5.1 Domaines Autonomes & Accueil des Connaissances
- **Page d'accueil des Connaissances (`/knowledge/books`)** : Les domaines sont désormais des entités métier autonomes (`knowledge_domains` : titre, description, couleur, soft delete), gérées directement dans le module Connaissances sur le même modèle que les sujets de révision (`RevisionSubject`), indépendamment de `metadata_categories`.
  - Chaque grand domaine est affiché sous forme de carte (grille 2 colonnes) avec pastille de couleur, compteur de manuels, boutons ✎ (modifier) et 🗑 (supprimer), et la liste cliquable de ses manuels (accès direct au lecteur `/read` et au sommaire `/toc`).
  - Les manuels sans domaine rattaché apparaissent dans une carte dédiée *« Général (Sans domaine) »*.
  - Le fil d'Ariane de chaque manuel (`/read` et `/toc`) affiche `Connaissances › [Domaine] › [Manuel] › ...` et permet de revenir directement à `/knowledge/books`.
  - Migration douce `024_knowledge_domains.sql` : les catégories `metadata_categories` déjà associées à des manuels existants sont automatiquement converties en `knowledge_domains` sans perte de données.
- **Formulaires d'édition (`/knowledge/pages/{id}/edit`, etc.)** : Les types de document et tags transversaux proposés dans les sélecteurs sont restreints via `ListForEntity(ctx, "knowledge")`. Si une fiche existante référence déjà un type ou tag historique non tagué "knowledge", celui-ci est maintenu dans la liste pour éviter toute perte d'assignation.
  - **Lecteur de Manuel (Vue "Book" `knowledge-reader.html`) & Composant Split Layout (`.split-layout-*`)** :
    - La vue de lecture d'un livre/manuel adopte le composant universel `.split-layout-container.is-view` de largeur $x + x + y = 1600px$ (`.split-layout-width`).
    - Volet latéral gauche (`.split-layout-sidebar`, $x = 320px$, dégradé bleu ciel `#f0f9ff` vers `#e0f2fe`) : navigation arborescente TOC (chapitres et pages) avec scroll dédié, mise en exergue du document actif et raccourci de réorganisation.
    - Espace principal droit (`.split-layout-main`, $x + y = 1280px$) : fil d'Ariane, badges transversaux, boutons d'action (édition), rendu Goldmark stylisé (`.knowledge-content`) et pagination séquentielle (Précédent / Suivant).
  - **Structure en Deux Colonnes (Master-Detail) des Formulaires & Classes Centralisées (`.split-form-*` / `.split-layout-*`)** : Le formulaire (`article-form.html` / `knowledge-page-edit.html`) utilise le composant centralisé défini dans `web/static/styles.css` :
    - `.split-form-container` / `.split-layout-container.is-form` : Cadre arrondi avec ombre et hauteur complète `calc(100vh - 8rem)`.
    - `.split-form-grid` / `.split-layout-grid` : Grille flexible Master-Detail `lg:grid-cols-[320px_1fr]`.
    - `.split-form-sidebar` / `.split-layout-sidebar` : Volet latéral bleu ciel de largeur $x = 320px$ (`w-80`), structuré en `.split-layout-sidebar-fields`, `.split-layout-sidebar-header` et `.split-layout-sidebar-footer`.
    - `.split-form-main` / `.split-layout-main` : Espace principal droite de largeur $x + y = 1280px$ (`80rem`), structuré en `.split-layout-main-header` et `.split-layout-main-body` (`flex-1 min-h-0`).
    - *Largeur globale* : Encadrée par `.split-layout-width` ($x + x + y = 1600px$) dans `base.html`.
    - *Intégrité HTMX* : La balise `<form>` enveloppe les deux colonnes de façon à soumettre l'intégralité des données en une seule requête `hx-post="/knowledge/pages/{id}/update"`.
  - **Éditeur WYSIWYG & Synchronisation Markdown** : Le formulaire intègre un éditeur riche visuel (TipTap 2 bundlé localement dans `web/static/vendor/editor.bundle.js` avec l'extension `tiptap-markdown`, 100 % hors ligne). Le conteneur visuel synchronise automatiquement le contenu avec le champ `<textarea name="content_markdown">` masqué.
  - **Styles de texte & Couleurs (`TextStyle` & `Color`)** : Palette de couleurs prédéfinies et sélecteur couleur libre intégrés à la barre d'outils. Les couleurs appliquées sont sérialisées en balises HTML `<span style="color: ...">` acceptées par Goldmark (`html.WithUnsafe()`).
  - **Coloration syntaxique (`CodeBlockLowlight` & `lowlight`)** : Insertion et édition de blocs de code avec coloration syntaxique automatique temps réel via la bibliothèque `lowlight` (langages Go, Python, JavaScript, TypeScript, SQL, HTML/XML, CSS, Bash, JSON, YAML, Rust). Un sélecteur de langage dédié permet de basculer la coloration. Côté lecteur (`knowledge-reader`), les blocs sont rehaussés par `highlight.js` et harmonisés avec la palette sombre de l'application.
  - **Tableaux personnalisables & Redimensionnement (`Table`, `TableRow`, `TableHeader`, `TableCell`)** : Intégration des extensions officielles TipTap avec redimensionnement interactif (`resizable: true`).
    - *Barre d'outils dédiée* : Insertion de tableau 3x3 par défaut, ajout/suppression de lignes et colonnes, fusion (`mergeCells`), scission (`splitCell`), bascule de cellule d'en-tête (`toggleHeaderCell`), suppression totale du tableau.
    - *Couleurs de cellules* : Extension personnalisée de `TableCell` et `TableHeader` avec attribut HTML `backgroundColor` (sérialisé sous `style="background-color: ..."`). Palette de couleurs rapides (nuances pastel, en-têtes sombres) et sélecteur couleur libre.
    - *Formules de calcul intégrées* : Script client léger (`window.computeTableFormula`) permettant de calculer la somme ($\Sigma$) ou la moyenne ($\bar{x}$) des valeurs numériques situées au-dessus dans la même colonne et de l'insérer dans la cellule courante.
    - *Persistance & Rendu Goldmark* : Les tableaux HTML riches avec attributs de fusion (`colspan`, `rowspan`) et styles inline (`background-color`) sont persistés tels quels et rendus fidèlement côté serveur par Goldmark configuré avec `extension.Table` et `html.WithUnsafe()`.
  - **Feuille de style dédiée & Typographie (`web/static/knowledges.css` & `.knowledge-content`)** :
    - La feuille de style externe `web/static/knowledges.css` (chargée via `base.html` et `@import` dans `styles.css`) applique la classe unifiée `.knowledge-content` sur l'ensemble des conteneurs de lecture et d'édition (`knowledge-reader.html`, `course-reader.html`, `knowledge-markdown-preview.html`, `knowledge-detail.html` et la surface TipTap d'`article-form.html`).
    - *Règles graphiques* : Hiérarchie typographique fine (H1 à H6 avec accents dégradés), tableaux zébrés et bordés, code inline pastel et blocs sombres macOS, listes à puces et checklists stylisées, citations avec barres d'accent et callouts Markdown (`.markdown-alert-note`, `.markdown-alert-tip`, `.markdown-alert-warning`, `.markdown-alert-important`).
  - **Cycle de vie HTMX** : Initialisation automatique via `htmx.onLoad` et `window.initWysiwygEditor`, synchronisation garantie avant envoi sur l'événement `htmx:configRequest`, destruction propre sur `htmx:beforeCleanupElement`, et redirection par l'en-tête `HX-Redirect` sur `POST /knowledge/pages/{id}/update`. Un bouton de bascule permet de commuter à tout moment entre le mode visuel WYSIWYG et la source Markdown brute.

---

## 6. Moteur de Synchronisation

- Les tables `knowledge_domains`, `knowledge_entries`, `knowledge_hierarchies` et `knowledge_entry_tags` sont entièrement prises en charge par `internal/core/sync`.
- Mappées dans `SyncPayload` sous `KnowledgeDomains`, `KnowledgeEntries`, `KnowledgeHierarchies` et `KnowledgeEntryTags`.
- Résolution de conflits Last-Write-Wins (LWW) basée sur `updated_at` pour les domaines et entrées, et idempotent insert pour les hiérarchies et tags.
- Ordre d'ingestion garanti : `knowledge_domains` ingéré avant `knowledge_entries`, puis `knowledge_hierarchies` et `knowledge_entry_tags` pour satisfaire les contraintes d'intégrité de clés étrangères.
