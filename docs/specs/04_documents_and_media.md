# Spécification Technique : Documents, Médias & Streaming Audio

Fiche de référence du module de gestion documentaire, d'images et de contenus audio (`internal/core/documents`).

---

## 1. Objectif Métier et Responsabilités

Le module **Documents & Media** gère le stockage, le traitement automatique, l'indexation et la restitution fluide des fichiers binaires (images, documents PDF, pistes audio, albums de musique) pour l'ensemble d'Adytum.

### Responsabilités principales :
- **Gestion Unifiée des Documents (`documents`)** : Typologies supportées `IMAGE`, `PDF`, `AUDIO`. Enregistrement avec métadonnées techniques complètes (taille, type MIME, nom d'origine, dimensions en pixels).
- **Génération Multi-Variantes d'Images (`document_variants`)** : Redimensionnement automatique lors de l'upload en trois variantes (`THUMB`, `MEDIUM`, `ORIGINAL`) en préservant le ratio d'aspect strict sans aucun upscaling artificiel.
- **Médiathèque Audio & Métadonnées ID3 (`audio_tracks`, `music_albums`)** : Extraction automatique des tags ID3 (artiste, album, année, genre, numéro de piste, pochette intégrée) et distinction entre enregistrements vocaux/génériques (`GENERIC_AUDIO`) et morceaux musicaux (`MUSIC`).
- **Streaming Audio Haute Performance avec En-tête `Range`** : Diffusion HTTP fluide, seekable (avance rapide, reprise), supportant de grands fichiers (MP3, WAV, FLAC, OGG) via `http.ServeContent`.
- **Rattachements Audio aux Connaissances (`entry_audio_attachments`)** : Liaison directe d'extraits sonores ou conférences audio à des fiches pédagogiques ou techniques.
- **Composant Partagé Sélecteur d'Image (`image-picker.html`)** : Modal interactive réutilisable permettant de parcourir les galeries et d'insérer instantanément une URL d'image dans l'éditeur Markdown des fiches ou des cours.

---

## 2. Schéma SQL Exhaustif

### 2.1 Galeries d'Images (`image_galleries`)

```sql
CREATE TABLE IF NOT EXISTS image_galleries (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT,
    category_id BIGINT REFERENCES metadata_categories(id) ON DELETE SET NULL,
    cover_image_id TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_image_galleries_cat ON image_galleries(category_id);
```

### 2.2 Documents Principaux (`documents`)

```sql
CREATE TABLE IF NOT EXISTS documents (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    original_filename TEXT NOT NULL,
    file_type TEXT NOT NULL CHECK (file_type IN ('IMAGE', 'PDF', 'AUDIO')),
    mime_type TEXT NOT NULL,
    file_path TEXT NOT NULL,
    file_size BIGINT NOT NULL,
    width INTEGER,
    height INTEGER,
    description TEXT,
    category_id BIGINT REFERENCES metadata_categories(id) ON DELETE SET NULL,
    gallery_id TEXT REFERENCES image_galleries(id) ON DELETE SET NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_documents_type ON documents(file_type);
CREATE INDEX IF NOT EXISTS idx_documents_category ON documents(category_id);
CREATE INDEX IF NOT EXISTS idx_documents_gallery ON documents(gallery_id);
```

### 2.3 Variantes d'Images (`document_variants`)

```sql
CREATE TABLE IF NOT EXISTS document_variants (
    id TEXT PRIMARY KEY,
    document_id TEXT NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    variant_type TEXT NOT NULL CHECK (variant_type IN ('THUMB', 'MEDIUM', 'ORIGINAL')),
    file_path TEXT NOT NULL,
    file_size BIGINT NOT NULL,
    width INTEGER NOT NULL,
    height INTEGER NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_doc_variants_doc_id ON document_variants(document_id);
```

### 2.4 Pistes Audio (`audio_tracks`) & Albums Musicaux (`music_albums`)

```sql
CREATE TABLE IF NOT EXISTS music_albums (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    artist_person_id BIGINT REFERENCES persons(id) ON DELETE SET NULL,
    release_year INTEGER,
    genre TEXT,
    cover_image_id TEXT REFERENCES documents(id) ON DELETE SET NULL,
    description TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_albums_artist ON music_albums(artist_person_id);
CREATE INDEX IF NOT EXISTS idx_albums_title ON music_albums(title);

CREATE TABLE IF NOT EXISTS audio_tracks (
    id TEXT PRIMARY KEY,
    document_id TEXT NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    kind TEXT NOT NULL DEFAULT 'MUSIC' CHECK (kind IN ('GENERIC_AUDIO', 'MUSIC')),
    title TEXT NOT NULL,
    artist TEXT NOT NULL DEFAULT 'Artiste inconnu',
    album TEXT NOT NULL DEFAULT 'Album inconnu',
    album_id TEXT REFERENCES music_albums(id) ON DELETE SET NULL,
    artist_person_id BIGINT REFERENCES persons(id) ON DELETE SET NULL,
    track_number INTEGER,
    duration_seconds INTEGER NOT NULL DEFAULT 0,
    genre TEXT,
    year INTEGER,
    cover_image_id TEXT REFERENCES documents(id) ON DELETE SET NULL,
    is_music BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_audio_tracks_doc ON audio_tracks(document_id);
CREATE INDEX IF NOT EXISTS idx_audio_tracks_kind ON audio_tracks(kind);
CREATE INDEX IF NOT EXISTS idx_audio_tracks_album_id ON audio_tracks(album_id);
CREATE INDEX IF NOT EXISTS idx_audio_tracks_artist_id ON audio_tracks(artist_person_id);
```

### 2.5 Extraits Audio Pédagogiques (`entry_audio_attachments`)

```sql
CREATE TABLE IF NOT EXISTS entry_audio_attachments (
    id TEXT PRIMARY KEY,
    entry_id BIGINT NOT NULL REFERENCES knowledge_entries(id) ON DELETE CASCADE,
    document_id TEXT NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    label TEXT NOT NULL,
    display_order INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_entry_audio ON entry_audio_attachments(entry_id);
```

---

## 3. Contrats de Domaine Go

### 3.1 Entités Métier (`internal/core/documents/domain`)

```go
type DocumentType string

const (
    DocumentTypeImage DocumentType = "IMAGE"
    DocumentTypePDF   DocumentType = "PDF"
    DocumentTypeAudio DocumentType = "AUDIO"
)

type VariantType string

const (
    VariantThumb    VariantType = "THUMB"    // Max 300px
    VariantMedium   VariantType = "MEDIUM"   // Max 1200px
    VariantOriginal VariantType = "ORIGINAL" // Format source optimisé
)

type Document struct {
    ID               string            `json:"id"`
    Title            string            `json:"title"`
    OriginalFilename string            `json:"original_filename"`
    FileType         DocumentType      `json:"file_type"`
    MimeType         string            `json:"mime_type"`
    FilePath         string            `json:"file_path"`
    FileSize         int64             `json:"file_size"`
    Width            *int              `json:"width,omitempty"`
    Height           *int              `json:"height,omitempty"`
    Description      string            `json:"description"`
    CategoryID       *int64            `json:"category_id,omitempty"`
    GalleryID        *string           `json:"gallery_id,omitempty"`
    Variants         []DocumentVariant `json:"variants,omitempty"`
    CreatedAt        time.Time         `json:"created_at"`
    UpdatedAt        time.Time         `json:"updated_at"`
    DeletedAt        *time.Time        `json:"deleted_at,omitempty"`
}

type DocumentVariant struct {
    ID          string      `json:"id"`
    DocumentID  string      `json:"document_id"`
    VariantType VariantType `json:"variant_type"`
    FilePath    string      `json:"file_path"`
    FileSize    int64       `json:"file_size"`
    Width       int         `json:"width"`
    Height      int         `json:"height"`
    CreatedAt   time.Time   `json:"created_at"`
}

type AudioTrack struct {
    ID              string     `json:"id"`
    DocumentID      string     `json:"document_id"`
    Kind            string     `json:"kind"` // 'GENERIC_AUDIO' ou 'MUSIC'
    Title           string     `json:"title"`
    Artist          string     `json:"artist"`
    Album           string     `json:"album"`
    AlbumID         *string    `json:"album_id,omitempty"`
    ArtistPersonID  *int64     `json:"artist_person_id,omitempty"`
    TrackNumber     *int       `json:"track_number,omitempty"`
    DurationSeconds int        `json:"duration_seconds"`
    Genre           string     `json:"genre,omitempty"`
    Year            *int       `json:"year,omitempty"`
    CoverImageID    *string    `json:"cover_image_id,omitempty"`
    IsMusic         bool       `json:"is_music"`
    CreatedAt       time.Time  `json:"created_at"`
    UpdatedAt       time.Time  `json:"updated_at"`
}
```

### 3.2 Moteur de Redimensionnement d'Images (`ImageResizer`)

Règle stricte d'évitement d'upscaling :
- Si la largeur et la hauteur de l'image source sont inférieures au seuil de la variante (ex. 300px pour `THUMB`), l'image n'est pas agrandie artificiellement afin de ne pas dégrader le ratio et la qualité binaire.
- Les ratios d'aspect originaux sont scrupuleusement conservés lors du downscaling.

```go
type ImageResizer interface {
    ProcessImage(srcPath, variantsDir, docID string) ([]DocumentVariant, int, int, error)
}
```

### 3.3 Interfaces des Repositories

```go
type DocumentRepository interface {
    Create(ctx context.Context, doc *Document) error
    GetByID(ctx context.Context, id string) (*Document, error)
    List(ctx context.Context, filter DocumentFilter) ([]Document, error)
    Update(ctx context.Context, doc *Document) error
    Delete(ctx context.Context, id string) error
    CreateVariant(ctx context.Context, v *DocumentVariant) error
    GetVariant(ctx context.Context, docID string, vType VariantType) (*DocumentVariant, error)
    ListVariants(ctx context.Context, docID string) ([]DocumentVariant, error)
}

type AudioRepository interface {
    CreateTrack(ctx context.Context, track *AudioTrack) error
    GetTrackByDocumentID(ctx context.Context, docID string) (*AudioTrack, error)
    ListTracks(ctx context.Context) ([]AudioTrack, error)
    CreateAlbum(ctx context.Context, album *MusicAlbum) error
    ListAlbums(ctx context.Context) ([]MusicAlbum, error)
    AttachToEntry(ctx context.Context, att *EntryAudioAttachment) error
    ListEntryAttachments(ctx context.Context, entryID int64) ([]EntryAudioAttachment, error)
}
```

---

## 4. Matrice des Routes HTTP et Endpoints HTMX

| Méthode | Route / URL | Type / Rendu | Rôle et Comportement |
| :--- | :--- | :--- | :--- |
| `GET` | `/documents` | Page `home` (`documents`) | Hub principal documents (filtrable Image, PDF, Audio) |
| `POST` | `/documents/upload` | Redirect `303` ou JSON `201` | Upload multipart d'un fichier binaire. Répond en JSON `{id, title, url, original_url, thumb_url}` si `Accept: application/json` |
| `GET` | `/documents/{id}/raw` | Binaire / HTTP stream | Rendu de la variante média (`?size=thumb/medium/original`) |
| `GET` | `/documents/picker` | Fragment `image-picker` | Modale réutilisable pour sélection et insertion directe d'image |
| `GET` | `/documents/audio/stream/{id}` | HTTP `206 Partial Content` | Streaming audio avec support seekable via header `Range` |
| `GET` | `/documents/api/images` | JSON / Fragment | API de sélection d'images pour le sélecteur partagé |
| `GET` | `/documents/audio` | Page `home` (`audio-list`) | Lecteur audio et bibliothèque musicale |
| `DELETE` | `/documents/{id}` | Fragment `document-list` | Suppression logique du document |

---

## 5. Règles Métier Strictes et Invariants

1. **Sécurisation du Stockage Physique des Fichiers** :
   - Les fichiers uploadés sont stockés dans le répertoire configuré (`UPLOAD_BASE_DIR`), cloisonnés par sous-dossiers (`images/`, `images/variants/`, `audio/`, `pdf/`).
   - L'identifiant physique est basé sur un UUID/Text unique, décorrélé du nom original de fichier pour empêcher toute collision ou traversée de répertoire (*Path Traversal*).

2. **Intégration WYSIWYG TipTap & Médiathèque Fluide** :
   - L'éditeur TipTap intègre `@tiptap/extension-image` pour l'insertion directe d'images avec persistance automatique en Markdown standard (`![alt](url)`).
   - Bouton "+ Image" : permet l'import direct de fichiers locaux via `POST /documents/upload` (variante `medium`) ou le choix dans la médiathèque via `/documents/picker`.
   - Les images insérées dans le contenu bénéficient d'un style unifié (`knowledges.css`) et d'une visionneuse interactive plein écran (Lightbox) au clic, résolvant automatiquement la variante originale haute résolution.

3. **Support Obligatoire du Header HTTP `Range` pour l'Audio** :
   - Le streaming des pistes audio délègue à `http.ServeContent` qui analyse automatiquement les en-têtes `Range: bytes=start-end` et répond avec un code HTTP `206 Partial Content`.
   - Permet aux lecteurs Web et TUI de naviguer librement dans la timeline sans télécharger l'intégralité du fichier.

4. **Intégrité des Variantes et Suppression en Cascade** :
   - La suppression d'un document (`documents`) purge physiquement et logiquement ses variantes générées (`document_variants`) via `ON DELETE CASCADE`.

