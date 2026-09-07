# Architecture Domain-Driven Design (DDD) & Hexagonale (`internal/`)

Ce document décrit l'organisation DDD et Hexagonale effective d'Adytum.

## Structure des Paquets

- `internal/core/` (Domaines Métier Cœurs)
  - `agenda/` : Blocks de temps et événements.
    - `domain/` : Entités `TimeBlock` et contrat `TimeBlockRepository`.
    - `application/` : Service `TimeBlockService`.
    - `adapters/in/web/` : Handlers HTTP Web / HTMX.
    - `adapters/in/tui/` : Modèle Bubbletea pour l'agenda.
    - `adapters/out/postgres/` & `adapters/out/sqlite/` : Persistance SQL.
  - `documents/` : Fichiers, galeries photos, pistes audio & albums de musique.
    - `domain/` : Entités `Document`, `DocumentVariant`, `Gallery`, `MusicAlbum`, `AudioTrack`, `EntryAudioAttachment`.
    - `application/` : Services `DocumentService`, `AudioService`, `AlbumService`, extraction de métadonnées audio ID3.
    - `adapters/in/web/` & `adapters/in/tui/` : Handlers et vues.
    - `adapters/out/postgres/` & `adapters/out/sqlite/` : Persistance SQL & stockage de fichiers.
  - `knowledge/` : Fiches de connaissances, cours, hiérarchie & révisions / flashcards.
    - `domain/` : Entités `KnowledgeEntry`, `CourseChapter`, `EntryPropertyValue`, `KnowledgeLink`, `RevisionSubject`, `RevisionCard`.
    - `application/` : Services `KnowledgeService`, `CourseService`, `RevisionService`.
    - `adapters/in/web/` & `adapters/in/tui/` : Handlers Web et modèles TUI (Fiches & Révisions).
    - `adapters/out/postgres/` & `adapters/out/sqlite/` : Persistance SQL.
  - `practical/` : Gestion des courses et achats.
    - `domain/` : Entités `ShoppingItem`, `ShoppingRun`, `ShoppingRunItem`.
    - `application/` : Service `ShoppingService`.
    - `adapters/in/web/` & `adapters/in/tui/` : Handlers Web et modèle TUI.
    - `adapters/out/postgres/` & `adapters/out/sqlite/` : Persistance SQL.
  - `projects/` : Gestion de projets et tâches.
    - `domain/` : Entités `Project`, `Task`.
    - `application/` : Services `ProjectService`, `TaskService`.
    - `adapters/in/web/` & `adapters/in/tui/` : Handlers Web et modèle TUI.
    - `adapters/out/postgres/` & `adapters/out/sqlite/` : Persistance SQL.
  - `sync/` : Moteur de synchronisation bidirectionnelle LWW.
    - `domain/` : Entités `SyncLog`, `SyncState`, DTO `SyncPayload`.
    - `application/` : Service `SyncEngineService`.
    - `adapters/out/postgres/` & `adapters/out/sqlite/` : Implémentations d'export incrémental et ingestion LWW.

- `internal/shared/` (Domaines & Infrastructure Partagés)
  - `classification/` : Métadonnées génériques (Types, Catégories, Tags, FieldDefinitions).
    - `domain/`, `application/`, `adapters/in/web/`, `adapters/in/tui/`, `adapters/out/postgres/`, `adapters/out/sqlite/`.
  - `contacts/` : Carnet de contacts (`Person`, `Organization`).
  - `postgres/` & `sqlite/` : Helper et initialisation des pools SQL.
  - `ui/` : Thème, palette de couleurs lipgloss, formulaires et styles TUI réutilisables.

---

## Règles de Responsabilités

- **`domain/`** : Purement Go. Entités, Value Objects, interfaces de Repository, validation métier et erreurs sentinelles. Ne dépend d'aucune infrastructure SQL ou HTTP/TUI.
- **`application/`** : Services applicatifs orchestrant le domaine, propageant le `context.Context` et enrichissant les erreurs.
- **`adapters/in/web/`** : Handlers HTTP standards (Go `net/http`) rendant du HTML via templates / HTMX et supportant les requêtes JSON.
- **`adapters/in/tui/`** : Sub-modèles Bubbletea implémentant les contrats TUI communs (`SetSize`, `Shortcuts`, `StatusMsg`, `IsTyping`, `Reload`).
- **`adapters/out/postgres/` & `adapters/out/sqlite/`** : Implémentation concrète de l'accès aux données PostgreSQL et SQLite.


