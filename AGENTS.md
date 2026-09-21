# AGENTS.md

## RÈGLES OPÉRATOIRES FONDAMENTALES (STRICTES ET NON NÉGOCIABLES)

### 1. SÉCURITÉ ENVIRONNEMENT
- **Utilise impérativement les paramètres de `.env.dev` (développement). L'accès, la lecture, l'inspection et la manipulation de `.env.prod` sont strictement proscrits.**
- Aucune commande, requête ou connexion ne doit viser des hôtes, bases de données ou identifiants de production.

### 2. CYCLE D'ACTION OBLIGATOIRE EN 4 ÉTAPES
Tout agent intervenant sur ce dépôt doit appliquer sans dérogation ce cycle pour chaque tâche :
- **Étape 1 (Lecture)** : Avant d'écrire ou de modifier du code pour une fonctionnalité, consulte systématiquement son fichier de spécification dans `docs/specs/` et les diagrammes associés dans `docs/diagrams/`.
- **Étape 2 (Implémentation)** : Respecte scrupuleusement l'architecture Hexagonale / DDD, la double compatibilité Postgres/SQLite (`modernc.org/sqlite`), et les conventions Go + HTMX du projet.
- **Étape 3 (Maintien documentaire)** : À CHAQUE intervention qui modifie un schéma de données, une route HTMX, une règle métier ou un comportement, METS IMMÉDIATEMENT À JOUR le fichier de spécification correspondant dans `docs/specs/` et consigne la migration dans `db/migrations/` et `db/migrations_sqlite/` si nécessaire.
- **Étape 4 (Maintien des diagrammes)** : Si le modèle de données ou l'architecture évolue, mets à jour immédiatement les fichiers PlantUML dans `docs/diagrams/` (`entities_erd.puml`, `architecture_hexagonal.puml`, `sync_flow.puml`).

## Vue d’ensemble
- `adytum` est une application Go monolithique orientée backoffice HTML: serveur HTTP stdlib + rendu serveur via templates + interactions HTMX + persistance PostgreSQL.
- Le point d’entrée est `cmd/web/main.go`; tout le bootstrap HTTP est dans `internal/app/app.go`.
- L’architecture suit `domain -> services -> database`, puis `app` orchestre HTTP et `view` orchestre les templates.

## Couches et flux
- `internal/domain/*.go` définit les entités et interfaces de repository; les services dépendent uniquement de ces interfaces.
- `internal/services/*.go` sont minces: ils propagent le `context.Context` et ajoutent surtout des messages d’erreur contextualisés (`"task service update: ..."`).
- `internal/database/*.go` contient les repositories SQL concrets et la validation d’entrée réelle (trim, champs requis, `sql.ErrNoRows`).
- `internal/app/app.go` instancie `database.NewClient(...)`, construit les services, puis déclare toutes les routes dans un seul fichier.
- Flux typique: requête HTTP -> handler dans `internal/app/app.go` -> service -> repository SQL -> `pageData` -> template `home`/partial.

## Patterns HTTP/UI à respecter
- Les pages HTML passent presque toutes par `renderer.Render(w, "home", pageData{Page: ...})`; `web/templates/pages/home.html` sélectionne ensuite le contenu selon `.Page`.
- La struct `pageData` (définie dans `internal/app/app.go`) porte tous les champs passés aux templates: `Title`, `Page`, `Tasks`, `Persons`, `Projects`, `MetadataTypes`, `MetadataCategories`, `MetadataTags`, `Project`, `ProjectTags`, `Task`, `Person`, `MetadataType`, `MetadataCategory`, `MetadataTag`, `TaskCount`, `PersonCount`. Tout nouveau handler doit peupler uniquement les champs nécessaires.
- Les listes partielles HTMX sont rendues par des templates nommés (`"task-list"`, `"project-list"`, `"metadata-type-list"`, `"metadata-category-list"`, `"metadata-tag-list"`, etc.) depuis `renderTaskList`, `renderProjectList`, `renderMetadataTypeList`, `renderMetadataCategoryList`, `renderMetadataTagList`, etc.
- Les handlers d'update supportent 2 modes: formulaire HTML (`POST /.../{id}/update`) et JSON/API (`PUT /.../{id}` ou `Content-Type/Accept: application/json`). Voir `updateTask`, `updatePerson`, `updateProject`.
- Les suppressions renvoient soit un redirect `303` soit un fragment HTML si l'en-tête `HX-Request: true` est présent.
- `parsePathID`, `isHTMXRequest`, `isJSONRequest` et `writeJSON` dans `internal/app/app.go` sont les helpers à réutiliser.
- Routes utilitaires existantes: `GET /healthz` (répond `"ok"`), `GET /static/` (fichiers statiques via `StaticDir()`), `GET /` (dashboard).
- Routes projet spécialisées: `GET /projects/{id}` (page détail avec tags via `FindEntityTags`) et `GET /projects/{id}/tasks` (liste des tâches du projet).
- Routes metadata: `/metadata/types`, `/metadata/categories`, `/metadata/tags` suivent chacune le même pattern CRUD complet (GET list/new/edit, POST create, POST update, PUT, DELETE).

## Templates et vues
- Les templates ne sont **pas** découverts automatiquement: toute nouvelle partial/page doit être ajoutée explicitement dans `internal/view/path.go` (`TemplatesFiles()`).
- `view.ProjectRoot()` résout la racine via `runtime.Caller`; `view.StaticDir()` retourne `web/static` par le même mécanisme; évitez d'introduire des chemins relatifs ad hoc ailleurs.
- Le layout principal est `web/templates/layouts/base.html`; Tailwind et HTMX sont chargés par CDN, sans pipeline front.

## Données et persistance
- `database.NewClient` ouvre PostgreSQL via `pgx` (`github.com/jackc/pgx/v5/stdlib`) puis appelle `migrate()`.
- Le schéma est auto-créé au démarrage par les `ensure*Schema` dans `internal/database/*_db.go`; `db/migrations/001_init.sql` sert surtout de schéma de référence, pas de source unique appliquée par l’app.
- Les références optionnelles sont stockées en `NULL` côté SQL mais exposées comme `0` côté Go via `COALESCE(..., 0)` et `NULLIF($n, 0)`.
- Les métadonnées génériques (`metadata_types`, `metadata_categories`, `metadata_tags`) utilisent `applicable_entity_types` comme chaîne CSV approximative filtrée via `LIKE '%task%'`; restez cohérent avec les valeurs existantes (`task`, `project`, `person`).
- Les tags sont associés génériquement via `entity_tag_associations`; l’exemple d’usage visible est `projectDetailPage` -> `metadataTags.FindEntityTags(ctx, "project", id)`.

## Synchronisation des données (Règle obligatoire par défaut)
- La synchronisation bidirectionnelle (`internal/core/sync`) est une exigence transversale de premier ordre.
- **Toute nouvelle ressource / entité persistée** doit obligatoirement être intégrée au moteur de synchronisation :
  1. Ajouter les champs correspondants dans le `SyncPayload` (`internal/core/sync/domain/payload.go`) et actualiser `TotalItemsCount()`.
  2. Implémenter l'export incrémental (`ExportChangesSince`) dans les adaptateurs SQLite et PostgreSQL (`internal/core/sync/adapters/out/sqlite/sync_db.go` et `postgres/sync_db.go`).
  3. Implémenter l'ingestion Last-Write-Wins (`ApplyIncomingChanges`) dans les adaptateurs SQLite et PostgreSQL en respectant l'ordre des contraintes de clés étrangères.
  4. Ajouter systématiquement les tests unitaires et de validation LWW/export dans `sync_db_test.go`.

## Parité Web & TUI (Règle obligatoire par défaut)
- **Toute fonctionnalité présente ou ajoutée dans l'application Web doit obligatoirement être implémentée également sous forme de modèle TUI** (`internal/core/<module>/adapters/in/tui`), sauf contre-indication explicite.
- Le menu à 2 niveaux TUI (`RenderTwoTierHeader` dans `internal/shared/ui/styles.go` et `AppModel` dans `cmd/tui/app.go`) doit refléter fidèlement la navigation de l'application Web :
  - `[F1] Organisation` : Agenda, Tâches, Personnes, Projets
  - `[F2] Connaissances` : Fiches, Révisions (Flashcards)
  - `[F3] Pratique` : Courses (Liste active, archivage/validation, historique)
  - `[F4] Paramètres` : Types, Catégories, Tags, Synchronisation
- Tout nouveau sous-modèle TUI doit implémenter le contrat Bubbletea attendu par `AppModel` : `SetSize`, `Shortcuts`, `StatusMsg`, `IsTyping`, `Reload`, et être testé unitairement dans `model_test.go`.

## Conventions locales importantes
- Les validations métier sont actuellement surtout dans les repositories, pas dans les services.
- Certaines conventions de nommage sont historiques et doivent être conservées pour compatibilité: `AdressFirstLine`, `AdressSecondLine`, colonne SQL `nickname` mappée sur le champ Go `NickName`.
- Les erreurs `sql.ErrNoRows` sont remontées pour produire des `404` dans les handlers; ne les masquez pas inutilement.
- Pour ajouter une nouvelle ressource CRUD, le pattern attendu est: entité/interface `domain` -> service mince -> repository SQL -> routes/handlers dans `internal/app/app.go` -> partials list/form/edit -> ajout dans `TemplatesFiles()` -> tests unitaires analogues.

## Workflows utiles
- Configuration locale: copier `.env.example` vers `.env.dev`; `internal/config/config.go` charge `.env.dev` via `godotenv.Load()` sans écraser les vraies variables d’environnement.
- Lancer PostgreSQL localement: `./scripts/start-postgres.sh` (Podman, image `postgres:16-alpine`, lit `.env.dev` si présent).
- Lancer l’application: `go run ./cmd/web`
- Tests rapides: `go test ./...`
- Suite projet recommandée: `./scripts/test.sh` ou `./scripts/test.sh --ci` (race detector + couverture, génère `.coverage/coverage.out`). Utiliser `--no-cover` pour ignorer la couverture.
- Les tests HTTP de référence sont dans `internal/app/app_test.go` et utilisent des **mocks in-memory** (pas go-sqlmock); les repositories utilisent `go-sqlmock` (ex. `internal/database/task_db_test.go`).

## Fichiers à lire en premier
- `internal/app/app.go`
- `internal/database/client.go`
- `internal/view/path.go`
- `web/templates/pages/home.html`
- `db/migrations/001_init.sql`

