package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"adytum/internal/core/documents/domain"
	contactsdomain "adytum/internal/shared/contacts/domain"
)

type AudioRepository struct {
	db *sql.DB
}

func NewAudioRepository(db *sql.DB) *AudioRepository {
	return &AudioRepository{db: db}
}

func EnsureAudioSchema(ctx context.Context, db *sql.DB) error {
	// 1. Assouplir le check de documents pour inclure AUDIO si nécessaire
	_, _ = db.ExecContext(ctx, "ALTER TABLE documents DROP CONSTRAINT IF EXISTS documents_file_type_check;")
	_, _ = db.ExecContext(ctx, "ALTER TABLE documents ADD CONSTRAINT documents_file_type_check CHECK (file_type IN ('IMAGE', 'PDF', 'AUDIO'));")

	// 2. Assure que music_albums existe
	if err := EnsureAlbumSchema(ctx, db); err != nil {
		return err
	}

	// 3. Tables audio
	const schemaTable = `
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
`
	if _, err := db.ExecContext(ctx, schemaTable); err != nil {
		return fmt.Errorf("ensure audio postgres schema: %w", err)
	}

	// Migrations idempotentes au cas où la table existait déjà sans ces colonnes
	_, _ = db.ExecContext(ctx, "ALTER TABLE audio_tracks ADD COLUMN IF NOT EXISTS kind TEXT NOT NULL DEFAULT 'MUSIC' CHECK (kind IN ('GENERIC_AUDIO', 'MUSIC'));")
	_, _ = db.ExecContext(ctx, "ALTER TABLE audio_tracks ADD COLUMN IF NOT EXISTS album_id TEXT REFERENCES music_albums(id) ON DELETE SET NULL;")
	_, _ = db.ExecContext(ctx, "ALTER TABLE audio_tracks ADD COLUMN IF NOT EXISTS artist_person_id BIGINT REFERENCES persons(id) ON DELETE SET NULL;")

	const schemaIndexes = `
CREATE INDEX IF NOT EXISTS idx_audio_tracks_doc ON audio_tracks(document_id);
CREATE INDEX IF NOT EXISTS idx_audio_tracks_artist ON audio_tracks(artist);
CREATE INDEX IF NOT EXISTS idx_audio_tracks_album ON audio_tracks(album);
CREATE INDEX IF NOT EXISTS idx_audio_tracks_kind ON audio_tracks(kind);
CREATE INDEX IF NOT EXISTS idx_audio_tracks_album_id ON audio_tracks(album_id);
CREATE INDEX IF NOT EXISTS idx_audio_tracks_artist_id ON audio_tracks(artist_person_id);
`
	if _, err := db.ExecContext(ctx, schemaIndexes); err != nil {
		return fmt.Errorf("ensure audio postgres schema indexes: %w", err)
	}

	return nil
}

func (r *AudioRepository) CreateTrack(ctx context.Context, track *domain.AudioTrack) error {
	if err := track.Validate(); err != nil {
		return err
	}
	const query = `
INSERT INTO audio_tracks (
    id, document_id, kind, title, artist, album, album_id, artist_person_id,
    track_number, duration_seconds, genre, year, cover_image_id, is_music, created_at, updated_at
) VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7, ''), NULLIF($8, 0), NULLIF($9, 0), $10, NULLIF($11, ''), NULLIF($12, 0), NULLIF($13, ''), $14, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);
`
	isMusic := track.Kind == domain.KindMusic

	_, err := r.db.ExecContext(ctx, query,
		track.ID,
		track.DocumentID,
		string(track.Kind),
		track.Title,
		track.Artist,
		track.Album,
		track.AlbumID,
		track.ArtistPersonID,
		track.TrackNumber,
		track.DurationSeconds,
		track.Genre,
		track.Year,
		track.CoverImageID,
		isMusic,
	)
	if err != nil {
		return fmt.Errorf("insert audio track postgres: %w", err)
	}
	return nil
}

const baseTrackSelect = `
SELECT 
    t.id, t.document_id, t.kind, t.title, 
    COALESCE(t.artist, ''), COALESCE(t.album, ''),
    COALESCE(t.album_id, ''), COALESCE(t.artist_person_id, 0),
    COALESCE(t.track_number, 0), t.duration_seconds, 
    COALESCE(t.genre, ''), COALESCE(t.year, 0), 
    COALESCE(t.cover_image_id, ''),
    t.created_at, t.updated_at,
    COALESCE(ma.title, ''), COALESCE(ma.cover_image_id, ''),
    COALESCE(p.first_name, ''), COALESCE(p.last_name, ''), COALESCE(p.nickname, '')
FROM audio_tracks t
LEFT JOIN music_albums ma ON t.album_id = ma.id
LEFT JOIN persons p ON t.artist_person_id = p.id
`

func scanTrack(scanner interface {
	Scan(dest ...any) error
}) (*domain.AudioTrack, error) {
	var (
		t                            domain.AudioTrack
		kindStr                      string
		albumTitle, albumCover       string
		pFirstName, pLastName, pNick string
	)
	err := scanner.Scan(
		&t.ID,
		&t.DocumentID,
		&kindStr,
		&t.Title,
		&t.Artist,
		&t.Album,
		&t.AlbumID,
		&t.ArtistPersonID,
		&t.TrackNumber,
		&t.DurationSeconds,
		&t.Genre,
		&t.Year,
		&t.CoverImageID,
		&t.CreatedAt,
		&t.UpdatedAt,
		&albumTitle,
		&albumCover,
		&pFirstName,
		&pLastName,
		&pNick,
	)
	if err != nil {
		return nil, err
	}
	t.Kind = domain.AudioTrackKind(kindStr)
	if !t.Kind.IsValid() {
		t.Kind = domain.KindMusic
	}
	t.AlbumTitle = albumTitle
	if t.CoverImageID == "" && albumCover != "" {
		t.CoverImageID = albumCover
	}

	if t.ArtistPersonID > 0 {
		t.ArtistPerson = &contactsdomain.Person{
			ID:        t.ArtistPersonID,
			FirstName: pFirstName,
			LastName:  pLastName,
			NickName:  pNick,
		}
		t.ArtistName = t.DisplayArtist()
	} else if t.Artist != "" {
		t.ArtistName = t.Artist
	}

	return &t, nil
}

func (r *AudioRepository) GetTrackByID(ctx context.Context, id string) (*domain.AudioTrack, error) {
	query := baseTrackSelect + ` WHERE t.id = $1;`
	row := r.db.QueryRowContext(ctx, query, id)
	track, err := scanTrack(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrTrackNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get audio track by id postgres: %w", err)
	}
	return track, nil
}

func (r *AudioRepository) GetTrackByDocumentID(ctx context.Context, docID string) (*domain.AudioTrack, error) {
	query := baseTrackSelect + ` WHERE t.document_id = $1;`
	row := r.db.QueryRowContext(ctx, query, docID)
	track, err := scanTrack(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrTrackNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get audio track by doc id postgres: %w", err)
	}
	return track, nil
}

func (r *AudioRepository) ListTracks(ctx context.Context, kind domain.AudioTrackKind) ([]domain.AudioTrack, error) {
	var query string
	var args []any

	if kind != "" && kind.IsValid() {
		query = baseTrackSelect + ` WHERE t.kind = $1 ORDER BY t.created_at DESC;`
		args = []any{string(kind)}
	} else {
		query = baseTrackSelect + ` ORDER BY t.created_at DESC;`
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list audio tracks postgres: %w", err)
	}
	defer rows.Close()

	var tracks []domain.AudioTrack
	for rows.Next() {
		track, err := scanTrack(rows)
		if err != nil {
			return nil, fmt.Errorf("scan audio track postgres: %w", err)
		}
		tracks = append(tracks, *track)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows audio tracks postgres: %w", err)
	}
	return tracks, nil
}

func (r *AudioRepository) ListTracksByAlbum(ctx context.Context, albumID string) ([]domain.AudioTrack, error) {
	query := baseTrackSelect + ` WHERE t.album_id = $1 ORDER BY t.track_number ASC, t.title ASC;`
	rows, err := r.db.QueryContext(ctx, query, albumID)
	if err != nil {
		return nil, fmt.Errorf("list audio tracks by album postgres: %w", err)
	}
	defer rows.Close()

	var tracks []domain.AudioTrack
	for rows.Next() {
		track, err := scanTrack(rows)
		if err != nil {
			return nil, fmt.Errorf("scan audio track by album postgres: %w", err)
		}
		tracks = append(tracks, *track)
	}
	return tracks, nil
}

func (r *AudioRepository) ListTracksByArtist(ctx context.Context, artistPersonID int64) ([]domain.AudioTrack, error) {
	query := baseTrackSelect + ` WHERE t.artist_person_id = $1 ORDER BY t.created_at DESC;`
	rows, err := r.db.QueryContext(ctx, query, artistPersonID)
	if err != nil {
		return nil, fmt.Errorf("list audio tracks by artist postgres: %w", err)
	}
	defer rows.Close()

	var tracks []domain.AudioTrack
	for rows.Next() {
		track, err := scanTrack(rows)
		if err != nil {
			return nil, fmt.Errorf("scan audio track by artist postgres: %w", err)
		}
		tracks = append(tracks, *track)
	}
	return tracks, nil
}

func (r *AudioRepository) UpdateTrack(ctx context.Context, track *domain.AudioTrack) error {
	if err := track.Validate(); err != nil {
		return err
	}
	const query = `
UPDATE audio_tracks
SET title = $1,
    kind = $2,
    artist = $3,
    album = $4,
    album_id = NULLIF($5, ''),
    artist_person_id = NULLIF($6, 0),
    track_number = NULLIF($7, 0),
    duration_seconds = $8,
    genre = NULLIF($9, ''),
    year = NULLIF($10, 0),
    cover_image_id = NULLIF($11, ''),
    updated_at = CURRENT_TIMESTAMP
WHERE id = $12;
`
	res, err := r.db.ExecContext(ctx, query,
		track.Title,
		string(track.Kind),
		track.Artist,
		track.Album,
		track.AlbumID,
		track.ArtistPersonID,
		track.TrackNumber,
		track.DurationSeconds,
		track.Genre,
		track.Year,
		track.CoverImageID,
		track.ID,
	)
	if err != nil {
		return fmt.Errorf("update audio track postgres: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected update track postgres: %w", err)
	}
	if n == 0 {
		return domain.ErrTrackNotFound
	}
	return nil
}

func (r *AudioRepository) DeleteTrack(ctx context.Context, id string) error {
	const query = `DELETE FROM audio_tracks WHERE id = $1;`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete audio track postgres: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected delete track postgres: %w", err)
	}
	if n == 0 {
		return domain.ErrTrackNotFound
	}
	return nil
}
