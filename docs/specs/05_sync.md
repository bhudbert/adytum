# Spécification Technique : Synchronisation Bidirectionnelle Hub & Spoke (LWW)

Fiche de référence du moteur de synchronisation décentralisé (`internal/core/sync`).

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
