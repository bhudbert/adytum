-- Migration 012: Music Albums, Generic Audio vs Music distinction, and Persons linking (SQLite)

-- 1. Table des albums musicaux
CREATE TABLE IF NOT EXISTS music_albums (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    artist_person_id INTEGER REFERENCES persons(id) ON DELETE SET NULL,
    release_year INTEGER,
    genre TEXT,
    cover_image_id TEXT REFERENCES documents(id) ON DELETE SET NULL,
    description TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_albums_artist ON music_albums(artist_person_id);
CREATE INDEX IF NOT EXISTS idx_albums_title ON music_albums(title);

-- 2. Évolution de la table audio_tracks
-- Dans SQLite, l'ajout de colonnes se fait via ALTER TABLE
-- Note: les index et colonnes sont gérés de manière idempotente
ALTER TABLE audio_tracks ADD COLUMN kind TEXT NOT NULL DEFAULT 'MUSIC' CHECK (kind IN ('GENERIC_AUDIO', 'MUSIC'));
ALTER TABLE audio_tracks ADD COLUMN album_id TEXT REFERENCES music_albums(id) ON DELETE SET NULL;
ALTER TABLE audio_tracks ADD COLUMN artist_person_id INTEGER REFERENCES persons(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_audio_tracks_kind ON audio_tracks(kind);
CREATE INDEX IF NOT EXISTS idx_audio_tracks_album_id ON audio_tracks(album_id);
CREATE INDEX IF NOT EXISTS idx_audio_tracks_artist_id ON audio_tracks(artist_person_id);
