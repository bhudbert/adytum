-- Migration 011: Audio Tracks and Knowledge Audio Attachments (PostgreSQL)

-- Permettre le type AUDIO dans la contrainte check de documents
ALTER TABLE documents DROP CONSTRAINT IF EXISTS documents_file_type_check;
ALTER TABLE documents ADD CONSTRAINT documents_file_type_check CHECK (file_type IN ('IMAGE', 'PDF', 'AUDIO'));

-- 1. Métadonnées musicales
CREATE TABLE IF NOT EXISTS audio_tracks (
    id TEXT PRIMARY KEY,
    document_id TEXT NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    artist TEXT NOT NULL DEFAULT 'Artiste inconnu',
    album TEXT NOT NULL DEFAULT 'Album inconnu',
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
CREATE INDEX IF NOT EXISTS idx_audio_tracks_artist ON audio_tracks(artist);
CREATE INDEX IF NOT EXISTS idx_audio_tracks_album ON audio_tracks(album);

-- 2. Rattachement direct d'extraits audio aux fiches de connaissances
CREATE TABLE IF NOT EXISTS entry_audio_attachments (
    id TEXT PRIMARY KEY,
    entry_id BIGINT NOT NULL REFERENCES knowledge_entries(id) ON DELETE CASCADE,
    document_id TEXT NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    label TEXT NOT NULL,
    display_order INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_entry_audio ON entry_audio_attachments(entry_id);
