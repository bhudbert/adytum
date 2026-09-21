# Spécification Technique : Synchronisation Bidirectionnelle Hub & Spoke, Sauvegarde & Restauration

Fiche de référence du moteur de synchronisation décentralisé (`internal/core/sync`) ainsi que des mécanismes d'exploitation de sauvegarde et restauration de base de données.

---

## 1. Objectif Métier et Responsabilités

Le moteur de **Synchronisation** permet la réplication bidirectionnelle fiable et déconnectée entre une instance centrale (Hub, typiquement serveur PostgreSQL) et des postes clients nomades ou stations locales (Spokes, sous SQLite ou PostgreSQL) tels que laptops, machines de bureau ou terminaux embarqués (Clockwork uConsole).

### Responsabilités principales :
- **Topologie Hub & Spoke Décentralisée** : Les Spokes synchronisent leurs données de manière périodique, au démarrage de l'application ou à la demande de l'utilisateur.
- **Protocole Push / Pull Transactionnel** :
  1. **Phase 1 (Push)** : Le client collecte et transmet au Hub toutes les mutations locales survenues depuis le dernier échange (`updated_at > last_sync_time`).
  2. **Phase 2 (Pull)** : Le client interroge le Hub pour obtenir le delta global des données consolidées sur le serveur depuis son précédent horodatage.
- **Résolution des Conflits Last-Write-Wins (LWW)** : En cas de modification concurrente d'une même entité, l'horodatage `updated_at` fait foi. La version la plus récente écrase la plus ancienne de manière déterministe.
- **Propagation des Suppressions Logiques (Soft Deletes)** : Les suppressions sont modélisées par un champ `deleted_at TIMESTAMPTZ` pour être répliquées sans perte de cohérence relationnelle.
- **Journalisation & Métriques d'Audit (`sync_logs`, `sync_state`)** : Traçabilité complète des exécutions (durée en millisecondes, volumes d'éléments émis/reçus, statut de succès ou détail des erreurs).
- **Interface Utilisateur & Parité TUI** : Écran de supervision `/settings/sync` sous Web HTMX et sous le raccourci `[F4] Paramètres -> Synchronisation` en mode TUI Bubble Tea.

---

## 2. Schéma SQL Exhaustif

### 2.1 Journal des Synchronisations (`sync_logs`)

```sql
CREATE TABLE IF NOT EXISTS sync_logs (
    id VARCHAR(36) PRIMARY KEY, -- UUID v4
    synced_at TIMESTAMP WITH TIME ZONE NOT NULL,
    sync_type VARCHAR(20) NOT NULL, -- 'MANUAL', 'AUTO_PERIODIC', 'STARTUP'
    direction VARCHAR(10) NOT NULL, -- 'PUSH', 'PULL', 'FULL'
    status VARCHAR(20) NOT NULL,    -- 'SUCCESS', 'FAILED', 'PARTIAL'
    items_sent_count INTEGER NOT NULL DEFAULT 0,
    items_received_count INTEGER NOT NULL DEFAULT 0,
    error_message TEXT,
    duration_ms INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_sync_logs_synced_at ON sync_logs(synced_at DESC);
CREATE INDEX IF NOT EXISTS idx_sync_logs_status ON sync_logs(status);
```

### 2.2 État Local de Synchronisation (`sync_state`)

```sql
CREATE TABLE IF NOT EXISTS sync_state (
    key VARCHAR(50) PRIMARY KEY, -- Ex: 'last_sync_time', 'hub_url', 'client_id'
    value TEXT NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);
```

---

## 3. Contrats de Domaine Go

### 3.1 Payload de Synchronisation Complet (`internal/core/sync/domain/payload.go`)

```go
type SyncPayload struct {
    Timestamp             time.Time                               `json:"timestamp"`
    ClientID              string                                  `json:"client_id,omitempty"`
    MetadataTypes         []classificationdomain.MetadataType     `json:"metadata_types,omitempty"`
    MetadataCategories    []classificationdomain.MetadataCategory `json:"metadata_categories,omitempty"`
    CategoryFields        []classificationdomain.FieldDefinition  `json:"category_fields,omitempty"`
    MetadataTags          []classificationdomain.MetadataTag      `json:"metadata_tags,omitempty"`
    EntityTagAssociations []EntityTagAssociationSync              `json:"entity_tag_associations,omitempty"`
    Organizations         []contactsdomain.Organization           `json:"organizations,omitempty"`
    Persons               []contactsdomain.Person                 `json:"persons,omitempty"`
    Projects              []projectsdomain.Project                `json:"projects,omitempty"`
    Tasks                 []projectsdomain.Task                   `json:"tasks,omitempty"`
    TimeBlocks            []agendadomain.TimeBlock                `json:"time_blocks,omitempty"`
    TimeBlockPersons      []TimeBlockPersonSync                   `json:"time_block_persons,omitempty"`
    KnowledgeEntries      []knowledgedomain.KnowledgeEntry        `json:"knowledge_entries,omitempty"`
    EntryPropertyValues   []knowledgedomain.EntryPropertyValue    `json:"entry_property_values,omitempty"`
    KnowledgeLinks        []knowledgedomain.KnowledgeLink         `json:"knowledge_links,omitempty"`
    CourseChapters        []knowledgedomain.CourseChapter         `json:"course_chapters,omitempty"`
    ShoppingItems         []practicaldomain.ShoppingItem          `json:"shopping_items,omitempty"`
    ShoppingRuns          []practicaldomain.ShoppingRun           `json:"shopping_runs,omitempty"`
    ShoppingRunItems      []practicaldomain.ShoppingRunItem       `json:"shopping_run_items,omitempty"`
    Documents             []documentsdomain.Document              `json:"documents,omitempty"`
    DocumentVariants      []documentsdomain.DocumentVariant       `json:"document_variants,omitempty"`
    Galleries             []documentsdomain.Gallery               `json:"galleries,omitempty"`
    MusicAlbums           []documentsdomain.MusicAlbum            `json:"music_albums,omitempty"`
    AudioTracks           []documentsdomain.AudioTrack            `json:"audio_tracks,omitempty"`
    EntryAudioAttachments []documentsdomain.EntryAudioAttachment  `json:"entry_audio_attachments,omitempty"`
}

func (p *SyncPayload) TotalItemsCount() int {
    // Calcule la somme globale des éléments contenus dans le payload
}
```

### 3.2 Interfaces des Repositories de Synchronisation

```go
type SyncRepository interface {
    ExportChangesSince(ctx context.Context, since time.Time) (*SyncPayload, error)
    ApplyIncomingChanges(ctx context.Context, payload *SyncPayload) error
    GetLastSyncTime(ctx context.Context) (time.Time, error)
    SetLastSyncTime(ctx context.Context, t time.Time) error
    CreateLog(ctx context.Context, log *SyncLog) error
    ListLogs(ctx context.Context, limit int) ([]SyncLog, error)
}
```

---

## 4. Matrice des Routes HTTP, Endpoints HTMX et Commandes TUI

| Méthode | Route / URL | Type / Fragment | Rôle et Comportement | Navigation TUI |
| :--- | :--- | :--- | :--- | :--- |
| `GET` | `/settings/sync` | Page `home` (`sync-dashboard`) | Tableau de bord de statut et historique des logs | `[F4] -> Synchronisation` |
| `POST` | `/settings/sync/run` | Fragment `sync-status` | Déclenche une synchronisation immédiate (Push puis Pull) | `s` dans vue sync |
| `POST` | `/api/v1/sync/push` | JSON API (M2M) | Endpoint Hub réceptionnant le payload Push d'un client | N/A (Machine-to-Machine) |
| `GET` | `/api/v1/sync/pull` | JSON API (M2M) | Endpoint Hub renvoyant le payload delta filtré par horodatage `since` | N/A (Machine-to-Machine) |

---

## 5. Règles Métier Strictes et Invariants

1. **Ordre d'Ingestion Strict pour le Respect des Clés Étrangères (FK)** :
   Lors de l'application locale des modifications (`ApplyIncomingChanges`), les entités doivent impérativement être insérées / mises à jour selon l'ordre strict de leurs dépendances pour éviter toute violation de contrainte d'intégrité :
   1. `MetadataTypes`, `MetadataCategories` (parents avant enfants), `MetadataTags`
   2. `CategoryFields`
   3. `Organizations` (parents avant enfants), `Persons`
   4. `Projects`, `Tasks`
   5. `TimeBlocks`, `TimeBlockPersons`, `EntityTagAssociations`
   6. `KnowledgeEntries`, `CourseChapters`, `EntryPropertyValues`, `KnowledgeLinks`
   7. `ShoppingItems`, `ShoppingRuns`, `ShoppingRunItems`
   8. `Galleries`, `Documents`, `DocumentVariants`, `MusicAlbums`, `AudioTracks`, `EntryAudioAttachments`

2. **Règle Last-Write-Wins (LWW)** :
   - Pour chaque enregistrement reçu : si l'entité existe déjà en base locale, la mise à jour n'est appliquée que si `incoming.updated_at > existing.updated_at`.
   - Si les horodatages sont strictement identiques, la valeur locale prévaut pour éviter des cycles d'écrasement oscillatoires.

3. **Préservation des Horodatages** :
   - L'application des deltas synchronisés ne doit **jamais** recalculer le `updated_at` à l'heure courante du serveur récepteur, mais doit conserver fidèlement l'horodatage source de la mutation d'origine.

4. **Exemption d'Authentification Utilisateur pour les Endpoints M2M** :
   - Les endpoints `/api/v1/sync/*` sont exemptés du cookie de session interactive utilisateur, mais sont protégés par un secret d'API machine (`SYNC_API_TOKEN`) ou un jeton de machine autorisée.

---

## 6. Sauvegarde et Restauration des Données (`backup-db.sh` & `restore-db.sh`)

Complémentaire au protocole de synchronisation applicative incrémentale (LWW), Adytum dispose de scripts shell dédiés pour les opérations d'exploitation, de sauvegarde ponctuelle/programmée et de reprise d'activité (PRA/PCA).

### 6.1 Stratégie Globale et Complémentarité

| Mécanisme | Périmètre | Fréquence / Déclencheur | Support Moteur | Rôle Principal |
| :--- | :--- | :--- | :--- | :--- |
| **Sync Hub & Spoke** | Deltas applicatifs incrémentaux (`updated_at`) | Périodique ou à la demande (`/settings/sync`, TUI) | PostgreSQL / SQLite | Réplication multi-postes nomades déconnectés |
| **Sauvegarde (`backup-db.sh`)** | Snapshot complet de la base de données | Manuel, avant maintenance, ou cron quotidien | PostgreSQL / SQLite | Sauvegarde froide/chaude, archivage compressé |
| **Restauration (`restore-db.sh`)** | Réinjection intégrale d'un snapshot | En cas d'incident, migration serveur, ou reset dev | PostgreSQL / SQLite | Reprise sur sinistre (PRA), rafraîchissement d'environnement |

---

### 6.2 Procédure de Sauvegarde (`scripts/backup-db.sh`)

Le script `scripts/backup-db.sh` génère une archive compressée horodatée dans le répertoire `backups/` :
- **Convention de nommage** : `adytum_<safe_env>_<YYYY-MM-DD_HH-MM-SS>.<ext>.gz`
  - Exemple PostgreSQL : `backups/adytum_developpement_2026-09-14_17-11-21.sql.gz`
  - Exemple SQLite : `backups/adytum_production_2026-09-14_17-11-21.db.gz`
- **Environnements supportés** :
  - **Obligatoire** : le fichier d'environnement doit impérativement être passé en argument (ex: `./scripts/backup-db.sh .env` ou `./scripts/backup-db.sh /chemin/vers/.env`). Tout appel sans fichier d'environnement s'arrête immédiatement en erreur (code 1).
- **Comportement PostgreSQL (`DB_DRIVER=postgres`)** :
  - Vérifie la présence de `podman` et l'état d'exécution du conteneur `$CONTAINER_NAME` (par défaut `adytum-postgres`).
  - Exécute `pg_dump -U $POSTGRES_USER -d $POSTGRES_DB` en streaming via `podman exec -i` et compresse à la volée avec `gzip`.
- **Comportement SQLite (`DB_DRIVER=sqlite`)** :
  - Vérifie l'existence du fichier `$DB_PATH`.
  - Compresse l'état instantané du fichier `.db` avec `gzip`.

#### Commandes usuelles de sauvegarde :

> [!IMPORTANT]
> Le fichier d'environnement est **strictement obligatoire**. Si aucun fichier d'environnement n'est fourni, le script s'arrête immédiatement en erreur avec le code de retour `1`.

```bash
# Sauvegarde en environnement local (charge .env)
./scripts/backup-db.sh .env

# Sauvegarde avec un fichier d'environnement personnalisé
./scripts/backup-db.sh .env.recette

# Exemple de tâche Cron pour sauvegarde quotidienne à 2h00
0 2 * * * cd /data/adytum && ./scripts/backup-db.sh .env >> /var/log/adytum-backup.log 2>&1
```

---

### 6.3 Procédure de Restauration (`scripts/restore-db.sh`)

Le script `scripts/restore-db.sh` permet de réinjecter une sauvegarde dans la base de données cible avec des sécurités strictes.

#### Caractéristiques et Garanties d'Intégrité :
1. **Fichier d'environnement obligatoire** :
   - Le fichier d'environnement cible doit être obligatoirement passé en argument (`./scripts/restore-db.sh <fichier_env> ...` ou `--env <fichier_env>`).
2. **Sélection automatique ou manuelle du backup** :
   - Si aucun fichier de sauvegarde n'est fourni, le script détecte et sélectionne automatiquement la sauvegarde la plus récente dans `backups/`.
   - L'utilisateur peut spécifier un fichier précis : `./scripts/restore-db.sh .env backups/adytum_developpement_...sql.gz`.
3. **Confirmation interactive de sécurité** :
   - Par défaut, le script affiche la base cible, le conteneur ou fichier concerné, et exige une confirmation textuelle explicite (`oui`/`y`) avant d'altérer les données.
   - L'option `-y` ou `--yes` permet de bypasser cette confirmation pour les scripts automatisés ou non-interactifs.
4. **Nettoyage propre du schéma PostgreSQL (Évitement des collisions FK / tables existantes)** :
   - Les dumps `pg_dump` standards contiennent des instructions `CREATE TABLE` et `COPY`. Si des tables existent déjà, l'injection échouerait avec des conflits d'unicité et de doublons.
   - Le script exécute préalablement :
     ```sql
     DROP SCHEMA IF EXISTS public CASCADE;
     CREATE SCHEMA public;
     ```
     garantissant une réinitialisation intégrale et sans résidus avant le rechargement du dump SQL.
5. **Sécurité SQLite** :
   - Avant écrasement du fichier de base SQLite, une copie de sécurité préalable est immédiatement réalisée sous la forme `${DB_PATH}.pre-restore.<timestamp>`.

#### Commandes usuelles de restauration :

> [!IMPORTANT]
> Le fichier d'environnement est **strictement obligatoire**. Si aucun fichier d'environnement n'est fourni, le script s'arrête immédiatement en erreur avec le code de retour `1`.

```bash
# Restaurer la sauvegarde la plus récente sur l'environnement local (confirmation interactive)
./scripts/restore-db.sh .env

# Restaurer une archive spécifique avec confirmation
./scripts/restore-db.sh .env backups/adytum_developpement_2026-09-14_17-11-21.sql.gz

# Restauration non-interactive forcée (CI/CD ou scripting automatisé)
./scripts/restore-db.sh .env backups/adytum_developpement_2026-09-14_17-11-21.sql.gz -y
```

