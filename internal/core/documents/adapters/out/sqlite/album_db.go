package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"adytum/internal/core/documents/domain"
	contactsdomain "adytum/internal/shared/contacts/domain"
)

type AlbumRepository struct {
	db *sql.DB
}

func NewAlbumRepository(db *sql.DB) *AlbumRepository {
	return &AlbumRepository{db: db}
}

func EnsureAlbumSchema(ctx context.Context, db *sql.DB) error {
	const schema = `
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
`
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("ensure music_albums sqlite schema: %w", err)
	}
	return nil
}

func (r *AlbumRepository) CreateAlbum(ctx context.Context, album *domain.MusicAlbum) error {
	if err := album.Validate(); err != nil {
		return err
	}
	const query = `
INSERT INTO music_albums (
    id, title, artist_person_id, release_year, genre, cover_image_id, description, created_at, updated_at
) VALUES (?, ?, NULLIF(?, 0), NULLIF(?, 0), NULLIF(?, ''), NULLIF(?, ''), NULLIF(?, ''), CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);
`
	_, err := r.db.ExecContext(ctx, query,
		album.ID,
		album.Title,
		album.ArtistPersonID,
		album.ReleaseYear,
		album.Genre,
		album.CoverImageID,
		album.Description,
	)
	if err != nil {
		return fmt.Errorf("insert music_album sqlite: %w", err)
	}
	return nil
}

func (r *AlbumRepository) GetAlbumByID(ctx context.Context, id string) (*domain.MusicAlbum, error) {
	const query = `
SELECT 
    a.id, a.title, COALESCE(a.artist_person_id, 0), COALESCE(a.release_year, 0), 
    COALESCE(a.genre, ''), COALESCE(a.cover_image_id, ''), COALESCE(a.description, ''), 
    a.created_at, a.updated_at,
    COALESCE(p.first_name, ''), COALESCE(p.last_name, ''), COALESCE(p.nickname, ''),
    COUNT(t.id) as track_count, COALESCE(SUM(t.duration_seconds), 0) as total_duration
FROM music_albums a
LEFT JOIN persons p ON a.artist_person_id = p.id
LEFT JOIN audio_tracks t ON a.id = t.album_id
WHERE a.id = ?
GROUP BY a.id, a.title, a.artist_person_id, a.release_year, a.genre, a.cover_image_id, a.description, a.created_at, a.updated_at, p.first_name, p.last_name, p.nickname;
`
	var (
		a         domain.MusicAlbum
		firstName string
		lastName  string
		nickName  string
	)
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&a.ID,
		&a.Title,
		&a.ArtistPersonID,
		&a.ReleaseYear,
		&a.Genre,
		&a.CoverImageID,
		&a.Description,
		&a.CreatedAt,
		&a.UpdatedAt,
		&firstName,
		&lastName,
		&nickName,
		&a.TrackCount,
		&a.TotalDurationSeconds,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrAlbumNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get music_album by id sqlite: %w", err)
	}

	if a.ArtistPersonID > 0 {
		a.ArtistPerson = &contactsdomain.Person{
			ID:        a.ArtistPersonID,
			FirstName: firstName,
			LastName:  lastName,
			NickName:  nickName,
		}
		a.ArtistName = a.DisplayArtist()
	}

	return &a, nil
}

func (r *AlbumRepository) FindAlbumByTitleAndArtist(ctx context.Context, title string, artistPersonID int64) (*domain.MusicAlbum, error) {
	var query string
	var args []any
	if artistPersonID > 0 {
		query = `SELECT id FROM music_albums WHERE LOWER(title) = LOWER(?) AND artist_person_id = ? LIMIT 1;`
		args = []any{strings.TrimSpace(title), artistPersonID}
	} else {
		query = `SELECT id FROM music_albums WHERE LOWER(title) = LOWER(?) LIMIT 1;`
		args = []any{strings.TrimSpace(title)}
	}

	var id string
	err := r.db.QueryRowContext(ctx, query, args...).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrAlbumNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find album by title sqlite: %w", err)
	}
	return r.GetAlbumByID(ctx, id)
}

func (r *AlbumRepository) ListAlbums(ctx context.Context) ([]domain.MusicAlbum, error) {
	const query = `
SELECT 
    a.id, a.title, COALESCE(a.artist_person_id, 0), COALESCE(a.release_year, 0), 
    COALESCE(a.genre, ''), COALESCE(a.cover_image_id, ''), COALESCE(a.description, ''), 
    a.created_at, a.updated_at,
    COALESCE(p.first_name, ''), COALESCE(p.last_name, ''), COALESCE(p.nickname, ''),
    COUNT(t.id) as track_count, COALESCE(SUM(t.duration_seconds), 0) as total_duration
FROM music_albums a
LEFT JOIN persons p ON a.artist_person_id = p.id
LEFT JOIN audio_tracks t ON a.id = t.album_id
GROUP BY a.id, a.title, a.artist_person_id, a.release_year, a.genre, a.cover_image_id, a.description, a.created_at, a.updated_at, p.first_name, p.last_name, p.nickname
ORDER BY a.title ASC;
`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list music_albums sqlite: %w", err)
	}
	defer rows.Close()

	var albums []domain.MusicAlbum
	for rows.Next() {
		var (
			a         domain.MusicAlbum
			firstName string
			lastName  string
			nickName  string
		)
		err := rows.Scan(
			&a.ID,
			&a.Title,
			&a.ArtistPersonID,
			&a.ReleaseYear,
			&a.Genre,
			&a.CoverImageID,
			&a.Description,
			&a.CreatedAt,
			&a.UpdatedAt,
			&firstName,
			&lastName,
			&nickName,
			&a.TrackCount,
			&a.TotalDurationSeconds,
		)
		if err != nil {
			return nil, fmt.Errorf("scan music_album sqlite: %w", err)
		}
		if a.ArtistPersonID > 0 {
			a.ArtistPerson = &contactsdomain.Person{
				ID:        a.ArtistPersonID,
				FirstName: firstName,
				LastName:  lastName,
				NickName:  nickName,
			}
			a.ArtistName = a.DisplayArtist()
		}
		albums = append(albums, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows music_albums sqlite: %w", err)
	}
	return albums, nil
}

func (r *AlbumRepository) ListAlbumsByArtist(ctx context.Context, artistPersonID int64) ([]domain.MusicAlbum, error) {
	const query = `
SELECT 
    a.id, a.title, COALESCE(a.artist_person_id, 0), COALESCE(a.release_year, 0), 
    COALESCE(a.genre, ''), COALESCE(a.cover_image_id, ''), COALESCE(a.description, ''), 
    a.created_at, a.updated_at,
    COALESCE(p.first_name, ''), COALESCE(p.last_name, ''), COALESCE(p.nickname, ''),
    COUNT(t.id) as track_count, COALESCE(SUM(t.duration_seconds), 0) as total_duration
FROM music_albums a
LEFT JOIN persons p ON a.artist_person_id = p.id
LEFT JOIN audio_tracks t ON a.id = t.album_id
WHERE a.artist_person_id = ?
GROUP BY a.id, a.title, a.artist_person_id, a.release_year, a.genre, a.cover_image_id, a.description, a.created_at, a.updated_at, p.first_name, p.last_name, p.nickname
ORDER BY a.release_year DESC, a.title ASC;
`
	rows, err := r.db.QueryContext(ctx, query, artistPersonID)
	if err != nil {
		return nil, fmt.Errorf("list music_albums by artist sqlite: %w", err)
	}
	defer rows.Close()

	var albums []domain.MusicAlbum
	for rows.Next() {
		var (
			a         domain.MusicAlbum
			firstName string
			lastName  string
			nickName  string
		)
		err := rows.Scan(
			&a.ID,
			&a.Title,
			&a.ArtistPersonID,
			&a.ReleaseYear,
			&a.Genre,
			&a.CoverImageID,
			&a.Description,
			&a.CreatedAt,
			&a.UpdatedAt,
			&firstName,
			&lastName,
			&nickName,
			&a.TrackCount,
			&a.TotalDurationSeconds,
		)
		if err != nil {
			return nil, fmt.Errorf("scan music_album sqlite: %w", err)
		}
		if a.ArtistPersonID > 0 {
			a.ArtistPerson = &contactsdomain.Person{
				ID:        a.ArtistPersonID,
				FirstName: firstName,
				LastName:  lastName,
				NickName:  nickName,
			}
			a.ArtistName = a.DisplayArtist()
		}
		albums = append(albums, a)
	}
	return albums, nil
}

func (r *AlbumRepository) UpdateAlbum(ctx context.Context, album *domain.MusicAlbum) error {
	if err := album.Validate(); err != nil {
		return err
	}
	const query = `
UPDATE music_albums
SET title = ?,
    artist_person_id = NULLIF(?, 0),
    release_year = NULLIF(?, 0),
    genre = NULLIF(?, ''),
    cover_image_id = NULLIF(?, ''),
    description = NULLIF(?, ''),
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?;
`
	res, err := r.db.ExecContext(ctx, query,
		album.Title,
		album.ArtistPersonID,
		album.ReleaseYear,
		album.Genre,
		album.CoverImageID,
		album.Description,
		album.ID,
	)
	if err != nil {
		return fmt.Errorf("update music_album sqlite: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected update music_album: %w", err)
	}
	if n == 0 {
		return domain.ErrAlbumNotFound
	}
	return nil
}

func (r *AlbumRepository) DeleteAlbum(ctx context.Context, id string) error {
	const query = `DELETE FROM music_albums WHERE id = ?;`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete music_album sqlite: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected delete music_album: %w", err)
	}
	if n == 0 {
		return domain.ErrAlbumNotFound
	}
	return nil
}
