# Spécification Technique : Persistance Duale & Système de Migrations (PostgreSQL & SQLite)

Fiche de référence des couches de persistance, de compatibilité SQL et du moteur de migration (`internal/shared/postgres`, `internal/shared/sqlite`, `db/migrations/`).

---

## 1. Objectif Métier et Responsabilités

Adytum est conçu pour fonctionner sans compromis de fonctionnalité dans deux modes d'exploitation distincts :
1. **Mode Hub / Serveur Central** : Persistance PostgreSQL 16+ via `github.com/jackc/pgx/v5/stdlib`, optimisée pour les accès concurrents et l'intégrité relationnelle stricte.
2. **Mode Spoke / Station Embarquée & Nomade** : Persistance SQLite 3 via le pilote pur Go `modernc.org/sqlite` (sans dépendance CGO), adaptée aux PC portables, machines de bureau hors ligne et terminaux ultra-mobiles (ex. Clockwork uConsole).

### Responsabilités principales :
- **Double Compatibilité Stricte** : Chaque table, index, clé étrangère et requête SQL doit être répliquée et testée à l'identique sous PostgreSQL et SQLite.
- **Migrations Incrémentales et Idempotentes** : Évolution progressive du schéma via scripts SQL numérotés (`db/migrations/*.sql` et `db/migrations_sqlite/*.sql`).
- **Suivi d'Exécution Idempotent (`schema_migrations`)** : Enregistrement de chaque version appliquée pour garantir qu'aucune migration n'est rejouée ou écrasée.
- **Fonctions d'Initialisation `Ensure*Schema`** : Mécanisme Go exécuté à l'amorçage (`internal/app/app.go`) vérifiant et garantissant l'état du schéma même en cas de base vierge.

---

## 2. Système de Migrations et Schéma de Suivi

### 2.1 Table de Suivi des Migrations (`schema_migrations`)

```sql
CREATE TABLE IF NOT EXISTS schema_migrations (
    version VARCHAR(255) PRIMARY KEY,
    applied_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);
```

### 2.2 Inventaire des Migrations Incrémentales (PostgreSQL & SQLite)

| N° | Fichier de migration | Domaine couvert | Tables créées ou modifiées |
| :--- | :--- | :--- | :--- |
| **001** | `001_init.sql` | Métadonnées de base, Tâches, Projets, Personnes | `metadata_types`, `metadata_categories`, `metadata_tags`, `entity_tag_associations`, `projects`, `tasks`, `persons` |
| **002** | `002_knowledge.sql` | Connaissances & Gabarits | `knowledge_entries`, `category_field_definitions`, `entry_property_values`, `knowledge_links` |
| **003** | `003_category_field_definitions.sql`| Consolidation attributs dynamiques | Évolution `category_field_definitions` avec contrainte unique et types |
| **004** | `004_knowledge_courses_and_markdown.sql` | Cours & Markdown | Colonnes `slug`, `entry_type`, `content_markdown` dans `knowledge_entries`, création de `course_structures` |
| **005** | `005_sync.sql` | Synchronisation Hub & Spoke | `sync_logs`, `sync_state` |
| **006** | `006_timeblock_allday_completed.sql`| Agenda | Colonnes `is_all_day`, `is_completed` dans `time_blocks` |
| **007** | `007_knowledge_type_id.sql` | Typage Connaissances | Colonne `type_id REFERENCES metadata_types(id)` dans `knowledge_entries` |
| **008** | `008_revision_cards.sql` | Flashcards progressives | `revision_subjects`, `revision_cards` (formats 2/3 étapes, soft delete) |
| **009** | `009_shopping.sql` | Courses du quotidien | `shopping_items`, `shopping_runs`, `shopping_run_items` |
| **010** | `010_documents.sql` | Documents & Médias | `image_galleries`, `documents`, `document_variants` (THUMB, MEDIUM, ORIGINAL) |
| **011** | `011_audio.sql` | Streaming Audio & ID3 | `audio_tracks`, `entry_audio_attachments`, mise à jour check `documents` |
| **012** | `012_music_albums_and_tracks.sql` | Albums & Musique | `music_albums`, colonnes `kind`, `album_id`, `artist_person_id` dans `audio_tracks` |
| **013** | `013_organizations_and_contacts.sql` | Organisations | Création initiale table `organizations` |
| **014** | `014_optional_person_fields.sql` | Données personnelles optionnelles | Assouplissement des contraintes NOT NULL sur `persons` |
| **015** | `015_auth_and_devices.sql` | Sécurité, Appareils & Sessions | `user_accounts`, `authorized_devices`, `user_sessions` |
| **016** | `016_organization_hierarchy.sql` | Hiérarchie des Organisations | `id TEXT PRIMARY KEY`, `type`, `parent_id REFERENCES organizations(id)`, `deleted_at` |
| **017** | `017_split_notes_and_knowledge.sql` | Scission Notes et Connaissances structurées | `notes`, `note_property_values`, `note_links`, `parent_id` dans `metadata_categories`, `knowledge_entries` (UUID), `knowledge_hierarchies` |
| **018** | `018_knowledge_classification_and_status.sql` | Classification multidimensionnelle & maturité documentaire | `type_id`, `status` dans `knowledge_entries`, table de jointure `knowledge_entry_tags` |
| **019** | `019_classification_hierarchy.sql` | Hiérarchie infinie Classification | `parent_id` dans `metadata_types` et `metadata_categories` (`ON DELETE CASCADE`), index associés |
| **020** | `020_person_organizations_history.sql` | Association temporelle & Historique d'Affiliations | `person_organizations` (`id TEXT PRIMARY KEY`, `person_id`, `organization_id`, `role_or_title`, `context_notes`, `start_date`, `end_date`, `is_current`, `deleted_at`) |
| **021** | `021_organization_types.sql` | Typage Hiérarchique des Organisations | Alignement des types : `ADMINISTRATION`, `COMPANY` (Entreprise), `POLE` (Pôle), `SERVICE` (Service), `TEAM` (Équipe) |
| **022** | `022_harmonize_category_field_definitions.sql` | Harmonisation des gabarits de champs | Alignement dual Postgres/SQLite des colonnes `data_type`, `required`, `enum_options`, `key` dans `category_field_definitions` |

---

## 3. Matrice de Correspondance des Types Duals (PostgreSQL vs SQLite)

| Type Conceptuel / Domaine | PostgreSQL (`pgx/v5`) | SQLite (`modernc.org/sqlite`) | Remarques d'implémentation |
| :--- | :--- | :--- | :--- |
| **Identifiant incrémental** | `BIGSERIAL PRIMARY KEY` | `INTEGER PRIMARY KEY AUTOINCREMENT` | Clés primaires historiques (int64) |
| **Identifiant UUID / Clé texte** | `TEXT PRIMARY KEY` | `TEXT PRIMARY KEY` | Utilisé pour `documents`, `user_sessions`, `organizations`, `sync_logs` |
| **Chaîne de caractères** | `TEXT` ou `VARCHAR(n)` | `TEXT` | SQLite ne restreint pas la longueur de `VARCHAR` |
| **Horodatage avec fuseau** | `TIMESTAMPTZ NOT NULL DEFAULT NOW()` | `DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP` | Stockage ISO-8601 UTC en SQLite |
| **Date pure** | `DATE NOT NULL` | `DATE NOT NULL` ou `TEXT` | Format `YYYY-MM-DD` |
| **Booléen** | `BOOLEAN NOT NULL DEFAULT FALSE` | `INTEGER NOT NULL DEFAULT 0` | Mappé automatiquement en `bool` par le driver Go |
| **JSON / JSONB** | `JSONB DEFAULT '[]'::jsonb` | `TEXT DEFAULT '[]'` | Sérialisation et désérialisation via `encoding/json` |
| **Entier grand format** | `BIGINT` | `INTEGER` | Types Go `int64` |

---

## 4. Architecture d'Initialisation au Démarrage (`internal/app/app.go`)

Au lancement de l'exécutable (`cmd/web` ou `cmd/tui`), le bootstrap identifie la variable d'environnement `DATABASE_DRIVER` :

### 4.1 Initialisation PostgreSQL (`DATABASE_DRIVER=postgres`)
1. Connexion via le pool `pgx` (`postgres.Open(dsn)`).
2. Exécution de `runPostgresMigrations(ctx, db)` qui invoque séquentiellement chaque `Ensure*Schema` de module selon l'ordre strict des clés étrangères :
   - 1. `classificationpostgres` : `EnsureMetadataTypeSchema`, `EnsureMetadataCategorySchema`, `EnsureCategoryFieldDefinitionSchema`, `EnsureMetadataTagSchema`
   - 2. `identitypostgres` : `EnsureOrganizationSchema` (clés textuelles `id TEXT PRIMARY KEY`)
   - 3. `contactspostgres` : `EnsurePersonSchema` (dépend d'organisations)
   - 4. `projectspostgres` : `EnsureProjectSchema` & `EnsureTaskSchema` (dépendent de types et catégories)
   - 5. `agendapostgres` : `EnsureTimeBlockSchema` (dépend de projets et personnes)
   - 6. `notespostgres.EnsureNotesSchema` & `knowledgepostgres.EnsureKnowledgeSchema`
   - 7. `practicalpostgres.EnsureShoppingSchema`
   - 8. `documentspostgres` : `EnsureDocumentSchema`, `EnsureAudioSchema`, `EnsureEntryAudioSchema`
   - 9. `authpostgres.EnsureAuthSchema`
   - 10. `syncpostgres.EnsureSyncSchema`

### 4.2 Initialisation SQLite (`DATABASE_DRIVER=sqlite`)
1. Ouverture du fichier `.sqlite3` ou en mémoire via `sqlite.Open(dbPath)`.
2. Activation des pragmas obligatoires :
   ```sql
   PRAGMA foreign_keys = ON;
   PRAGMA journal_mode = WAL;
   PRAGMA synchronous = NORMAL;
   PRAGMA busy_timeout = 5000;
   ```
3. Exécution de `runSQLiteMigrations(ctx, db)` appelant les adaptateurs `sqlite.Ensure*Schema` dans le même ordre strict des dépendances relationnelles.

---

## 5. Règles Métier Strictes et Invariants

1. **Règle Absolue sur l'Environnement Local** :
   - **Interdiction formelle** de cibler ou d'exécuter des migrations vers `.env.prod`. Toute opération d'initialisation ou de validation est strictement confinée aux paramètres du fichier `../../.env.dev` local.

2. **Idempotence Obligatoire de Toutes les Migrations** :
   - Les créations de tables doivent utiliser systématiquement `CREATE TABLE IF NOT EXISTS`.
   - Les ajouts de colonnes doivent utiliser `ALTER TABLE ... ADD COLUMN IF NOT EXISTS`.
   - Les créations d'index doivent utiliser `CREATE INDEX IF NOT EXISTS`.

3. **Préservation de l'Ordre des Dépendances** :
   - Les tables référencées par des clés étrangères (`metadata_categories`, `metadata_types`, `organizations`, `documents`) doivent impérativement être créées ou migrées avant les tables dépendantes (`category_field_definitions`, `tasks`, `persons`, `document_variants`, `audio_tracks`).

4. **Gestion des Références Nulles vs Zéro** :
   - Dans les requêtes SQL, toute clé étrangère numérique optionnelle est traduite via `COALESCE(col, 0)` en lecture et `NULLIF($n, 0)` en écriture, assurant une correspondance propre avec les types Go `int64` (où `0` représente l'absence de lien).
