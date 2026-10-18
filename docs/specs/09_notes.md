# Spécification Technique : Notes Autonomes & Fiches Pratiques (`internal/core/notes`)

Fiche de référence du module de prise de notes simples, fiches techniques et flashcards de révision (`internal/core/notes`).

---

## 1. Objectif Métier et Responsabilités

Le module **Notes** (issu de la scission du module historique de connaissances) est dédié à la prise de notes rapide, aux fiches techniques descriptives, aux brouillons personnels et aux cycles de révision espacée (Flashcards).

### Responsabilités principales :
- **Fiches et Notes Autonomes (`notes`)** : Enregistrement de documents unitaires sans arborescence obligatoire, qualifiés par catégorie et type de métadonnées.
- **Attributs Dynamiques (`note_property_values`)** : Saisie de valeurs personnalisées selon le schéma défini par la catégorie rattachée (`category_field_definitions`).
- **Graphe Relationnel Transverse (`note_links`)** : Connexion multidirectionnelle entre notes et avec les autres entités Adytum (`person`, `project`, `task`).
- **Révisions Espacées et Mémorisation Active (`revision_subjects`, `revision_cards`)** : Suivi de decks de révision avec formats 2 ou 3 étapes, affichage séquentiel et gestion d'erreurs.
- **Rattachement Audio (`entry_audio_attachments`)** : Liaison de pistes sonores et mémos vocaux aux fiches.
- **Double persistance & synchronisation** : PostgreSQL 16+ et SQLite 3, avec synchronisation incrémentale Last-Write-Wins.

---

## 2. Schéma SQL Exhaustif

### 2.1 Table des Notes (`notes`)

```sql
CREATE TABLE IF NOT EXISTS notes (
    id BIGSERIAL PRIMARY KEY, -- INTEGER PRIMARY KEY AUTOINCREMENT sous SQLite
    title TEXT NOT NULL,
    category_id BIGINT REFERENCES metadata_categories(id) ON DELETE SET NULL,
    type_id BIGINT REFERENCES metadata_types(id) ON DELETE SET NULL,
    slug VARCHAR(255),
    summary TEXT NOT NULL DEFAULT '',
    content_markdown TEXT NOT NULL DEFAULT '',
    entry_type VARCHAR(50) NOT NULL DEFAULT 'NOTE',
    is_published BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_notes_category ON notes(category_id);
CREATE INDEX IF NOT EXISTS idx_notes_type_id ON notes(type_id);
CREATE INDEX IF NOT EXISTS idx_notes_created_at ON notes(created_at DESC);
```

### 2.2 Table des Propriétés Dynamiques (`note_property_values`)

```sql
CREATE TABLE IF NOT EXISTS note_property_values (
    id BIGSERIAL PRIMARY KEY,
    note_id BIGINT NOT NULL REFERENCES notes(id) ON DELETE CASCADE,
    field_definition_id BIGINT REFERENCES category_field_definitions(id) ON DELETE SET NULL,
    key TEXT NOT NULL,
    value TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_note_property_values_note_key UNIQUE (note_id, key)
);

CREATE INDEX IF NOT EXISTS idx_note_property_values_note ON note_property_values(note_id);
```

### 2.3 Table des Liens Transverses (`note_links`)

```sql
CREATE TABLE IF NOT EXISTS note_links (
    id BIGSERIAL PRIMARY KEY,
    source_id BIGINT NOT NULL REFERENCES notes(id) ON DELETE CASCADE,
    target_type VARCHAR(64) NOT NULL DEFAULT 'note',
    target_id BIGINT NOT NULL,
    relation_type VARCHAR(64) NOT NULL,
    notes TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_note_links_source ON note_links(source_id);
CREATE INDEX IF NOT EXISTS idx_note_links_target ON note_links(target_type, target_id);
```

---

## 3. Architecture Hexagonale & DDD

### 3.1 Entités du Domaine (`internal/core/notes/domain`)
- `KnowledgeEntry` : Représente une note ou fiche avec ses propriétés et métadonnées.
- `EntryPropertyValue` : Attribut clé-valeur dynamique typé.
- `KnowledgeLink` : Relation orientée vers une autre note ou entité.
- `RevisionSubject` : Sujet ou paquet de cartes de révision.
- `RevisionCard` : Carte mémoire avec étape d'indice et de réponse finale.

### 3.2 Ports de Sortie (Repository Interfaces)
- `KnowledgeEntryRepository` : Opérations CRUD sur `notes`.
- `EntryPropertyValueRepository` : Gestion des attributs dynamiques par note.
- `KnowledgeLinkRepository` : Gestion des liens d'association.
- `RevisionSubjectRepository` & `RevisionCardRepository` : Gestion des flashcards.

### 3.3 Couche Application (`internal/core/notes/application`)
- `KnowledgeService` : Orchestration de la création, mise à jour, prévisualisation Markdown et filtres de notes.
  - **Dédoublonnage automatique des slugs** : La méthode `ensureUniqueSlug` garantit l'unicité du slug sur `notes(slug)` (`idx_notes_slug`). En cas de collision (titres identiques ou slug déjà alloué), un suffixe numérique séquentiel (`-2`, `-3`, etc.) est automatiquement attribué.
- `RevisionService` : Logique d'apprentissage, tirage de cartes, incrémentation de statistiques de rétention.

### 3.4 Adaptateurs d'Entrée
- `web/handler.go` : Handlers HTTP pour les vues et fragments HTMX sous `/notes/*`.
- `web/revision_handler.go` : Handlers pour `/notes/revisions/*`.
- `tui/model.go` : Modèle Bubbletea pour l'interface console (liste, création, édition).

---

## 4. Points d'Accès Web & Routes HTMX

| Méthode | Route | Description | Rendu / Réponse |
| :--- | :--- | :--- | :--- |
| `GET` | `/notes` | Liste des notes filtrable par catégorie | Page complète ou partial `knowledge-list` |
| `GET` | `/notes/new` | Formulaire de création d'une note (composant centralisé `.split-form-*` : bandeau bleu ciel $x=320px$ et éditeur pleine hauteur $x+y=1280px$) | Page `home` avec partial `knowledge-form` |
| `POST` | `/notes` | Enregistrement d'une nouvelle note (soumission unifiée formulaire 2 colonnes) | Redirection `303 /notes` |
| `GET` | `/notes/{id}` | Détail d'une note et ses propriétés | Page `home` avec partial `knowledge-detail` |
| `GET` | `/notes/{id}/edit` | Formulaire d'édition d'une note (composant centralisé `.split-form-*` : bandeau bleu ciel $x=320px$ et éditeur pleine hauteur $x+y=1280px$) | Partial `knowledge-edit-form` |
| `POST` | `/notes/{id}/update` | Mise à jour des données d'une note (soumission unifiée formulaire 2 colonnes) | Redirection `303 /notes/{id}` |
| `DELETE` | `/notes/{id}` | Suppression d'une note | Redirection ou fragment vide HTMX |
| `GET` | `/notes/fields-template` | Schéma dynamique de formulaire selon catégorie | Partial `knowledge-fields-template` |
| `POST` | `/notes/preview-markdown`| Prévisualisation instantanée Markdown (classe `.knowledge-content`) | Fragment HTML rendu |
| `GET` | `/notes/revisions` | Tableau de bord des paquets de révision | Partial `revision-hub` |
| `GET` | `/notes/revisions/play` | Session interactive de flashcards | Partial `revision-player` |

### 4.1 Rendu Typographique & Feuille de Style (`knowledges.css`)
- **Feuille de style dédiée** : `web/static/knowledges.css` définit les styles du composant de lecture et d'édition `.knowledge-content`.
- **Composants stylisés** : Titres H1 à H6 avec séparateurs dégradés, listes de tâches (`ul.task-list`), tableaux bordés et zébrés (`table`), blocs de code dark (`pre code`), callouts Markdown (`.markdown-alert-*`) et typographie enrichie.
- **Points d'application** : `knowledge-detail.html`, `knowledge-markdown-preview.html`, `knowledge-reader.html`, `course-reader.html` et éditeur TipTap (`article-form.html`).

---

## 5. Synchronisation & Résolution de Conflits

- Mappé dans `SyncPayload` sous les collections `Notes`, `NotePropertyValues`, et `NoteLinks`.
- Export incrémental via `updated_at > :since`.
- Ingestion LWW (Last-Write-Wins) par vérification de `updated_at` entrant vs existant.
