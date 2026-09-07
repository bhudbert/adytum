package application

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"adytum/internal/core/documents/domain"
	contactsdomain "adytum/internal/shared/contacts/domain"

	"github.com/google/uuid"
)

type AudioService struct {
	docRepo        domain.DocumentRepository
	audioRepo      domain.AudioTrackRepository
	albumRepo      domain.AlbumRepository
	personRepo     contactsdomain.PersonRepository
	entryAudioRepo domain.EntryAudioRepository
	resizer        domain.ImageResizer
	extractor      domain.AudioTagExtractor
	uploadBaseDir  string
}

func NewAudioService(
	docRepo domain.DocumentRepository,
	audioRepo domain.AudioTrackRepository,
	albumRepo domain.AlbumRepository,
	personRepo contactsdomain.PersonRepository,
	entryAudioRepo domain.EntryAudioRepository,
	resizer domain.ImageResizer,
	extractor domain.AudioTagExtractor,
	uploadBaseDir string,
) *AudioService {
	if uploadBaseDir == "" {
		uploadBaseDir = "./data/uploads"
	}
	return &AudioService{
		docRepo:        docRepo,
		audioRepo:      audioRepo,
		albumRepo:      albumRepo,
		personRepo:     personRepo,
		entryAudioRepo: entryAudioRepo,
		resizer:        resizer,
		extractor:      extractor,
		uploadBaseDir:  uploadBaseDir,
	}
}

func (s *AudioService) EnsureDirectories() error {
	dirs := []string{
		filepath.Join(s.uploadBaseDir, "audio"),
		filepath.Join(s.uploadBaseDir, "documents"),
		filepath.Join(s.uploadBaseDir, "images", "variants"),
	}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("create audio dir %s: %w", dir, err)
		}
	}
	return nil
}

type UploadAudioOptions struct {
	Kind           domain.AudioTrackKind
	ArtistPersonID int64
	AlbumID        string
	NewAlbumTitle  string
}

func (s *AudioService) UploadAudio(
	ctx context.Context,
	originalFilename string,
	providedMime string,
	src io.Reader,
	opts UploadAudioOptions,
) (*domain.AudioTrack, error) {
	if err := s.EnsureDirectories(); err != nil {
		return nil, err
	}

	fileType, detectedMime := detectFileTypeAndMime(originalFilename, providedMime)
	if fileType != domain.FileTypeAudio {
		return nil, fmt.Errorf("%w: format audio non reconnu pour %s", domain.ErrInvalidFileType, originalFilename)
	}

	if opts.Kind == "" || !opts.Kind.IsValid() {
		opts.Kind = domain.KindMusic
	}

	docID := uuid.New().String()
	sanitizedName := sanitizeFilename(originalFilename)
	destPath := filepath.Join(s.uploadBaseDir, "audio", fmt.Sprintf("%s_%s", docID, sanitizedName))

	out, err := os.Create(destPath)
	if err != nil {
		return nil, fmt.Errorf("create audio file: %w", err)
	}
	defer out.Close()

	written, err := io.Copy(out, src)
	if err != nil {
		_ = os.Remove(destPath)
		return nil, fmt.Errorf("write audio file: %w", err)
	}
	_ = out.Close()

	// Extraction des métadonnées (ID3 / FLAC)
	var meta *domain.ExtractedAudioMetadata
	if s.extractor != nil {
		f, openErr := os.Open(destPath)
		if openErr == nil {
			extracted, extErr := s.extractor.Extract(f)
			_ = f.Close()
			if extErr == nil && extracted != nil {
				meta = extracted
			}
		}
	}
	if meta == nil {
		meta = &domain.ExtractedAudioMetadata{}
	}

	title := strings.TrimSpace(meta.Title)
	if title == "" {
		title = strings.TrimSuffix(filepath.Base(originalFilename), filepath.Ext(originalFilename))
		if title == "" {
			title = "Piste audio sans titre"
		}
	}

	artist := strings.TrimSpace(meta.Artist)
	album := strings.TrimSpace(meta.Album)

	// Résolution Artiste / Personne si Musique
	if opts.Kind == domain.KindMusic {
		if opts.ArtistPersonID == 0 && artist != "" && s.personRepo != nil {
			if persons, pErr := s.personRepo.List(ctx); pErr == nil {
				lowerArtist := strings.ToLower(artist)
				for _, p := range persons {
					fullName := strings.ToLower(strings.TrimSpace(p.FirstName + " " + p.LastName))
					if strings.ToLower(p.NickName) == lowerArtist ||
						fullName == lowerArtist ||
						strings.ToLower(p.LastName) == lowerArtist {
						opts.ArtistPersonID = p.ID
						break
					}
				}
			}
		}

		if opts.ArtistPersonID > 0 && s.personRepo != nil {
			if p, pErr := s.personRepo.FindByID(ctx, opts.ArtistPersonID); pErr == nil {
				if p.NickName != "" {
					artist = p.NickName
				} else {
					artist = strings.TrimSpace(p.FirstName + " " + p.LastName)
				}
			}
		}

		if artist == "" {
			artist = "Artiste inconnu"
		}
		if album == "" {
			album = "Album inconnu"
		}
	} else {
		// Generic Audio
		if artist == "" && opts.ArtistPersonID > 0 && s.personRepo != nil {
			if p, pErr := s.personRepo.FindByID(ctx, opts.ArtistPersonID); pErr == nil {
				if p.NickName != "" {
					artist = p.NickName
				} else {
					artist = strings.TrimSpace(p.FirstName + " " + p.LastName)
				}
			}
		}
		album = ""
	}

	// Extraction et enregistrement automatique de la pochette intégrée
	var coverImageID string
	if meta.CoverImage != nil && len(meta.CoverImage.Data) > 0 && s.resizer != nil {
		coverID, coverErr := s.saveCoverArt(ctx, meta.CoverImage, album, artist)
		if coverErr == nil && coverID != "" {
			coverImageID = coverID
		}
	}

	// Résolution / Création de l'Album pour la musique
	var albumID string
	if opts.Kind == domain.KindMusic && s.albumRepo != nil {
		if opts.AlbumID != "" {
			if alb, albErr := s.albumRepo.GetAlbumByID(ctx, opts.AlbumID); albErr == nil {
				albumID = alb.ID
				album = alb.Title
				if coverImageID == "" && alb.CoverImageID != "" {
					coverImageID = alb.CoverImageID
				} else if coverImageID != "" && alb.CoverImageID == "" {
					alb.CoverImageID = coverImageID
					_ = s.albumRepo.UpdateAlbum(ctx, alb)
				}
			}
		} else if strings.TrimSpace(opts.NewAlbumTitle) != "" {
			newTitle := strings.TrimSpace(opts.NewAlbumTitle)
			newAlb := &domain.MusicAlbum{
				ID:             uuid.New().String(),
				Title:          newTitle,
				ArtistPersonID: opts.ArtistPersonID,
				ReleaseYear:    meta.Year,
				Genre:          meta.Genre,
				CoverImageID:   coverImageID,
			}
			if cErr := s.albumRepo.CreateAlbum(ctx, newAlb); cErr == nil {
				albumID = newAlb.ID
				album = newTitle
			}
		} else if album != "" && album != "Album inconnu" {
			// Recherche automatique ou création à la volée
			foundAlb, findErr := s.albumRepo.FindAlbumByTitleAndArtist(ctx, album, opts.ArtistPersonID)
			if findErr == nil && foundAlb != nil {
				albumID = foundAlb.ID
				album = foundAlb.Title
				if coverImageID == "" && foundAlb.CoverImageID != "" {
					coverImageID = foundAlb.CoverImageID
				} else if coverImageID != "" && foundAlb.CoverImageID == "" {
					foundAlb.CoverImageID = coverImageID
					_ = s.albumRepo.UpdateAlbum(ctx, foundAlb)
				}
			} else {
				autoAlb := &domain.MusicAlbum{
					ID:             uuid.New().String(),
					Title:          album,
					ArtistPersonID: opts.ArtistPersonID,
					ReleaseYear:    meta.Year,
					Genre:          meta.Genre,
					CoverImageID:   coverImageID,
				}
				if cErr := s.albumRepo.CreateAlbum(ctx, autoAlb); cErr == nil {
					albumID = autoAlb.ID
				}
			}
		}
	}

	// 1. Création de l'entité Document
	doc := &domain.Document{
		ID:               docID,
		Title:            title,
		OriginalFilename: originalFilename,
		FileType:         domain.FileTypeAudio,
		MimeType:         detectedMime,
		FilePath:         destPath,
		FileSize:         written,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}
	if err := s.docRepo.Create(ctx, doc); err != nil {
		_ = os.Remove(destPath)
		return nil, fmt.Errorf("save audio document: %w", err)
	}

	// 2. Création de l'entité AudioTrack
	trackID := uuid.New().String()
	track := &domain.AudioTrack{
		ID:              trackID,
		DocumentID:      docID,
		Kind:            opts.Kind,
		Title:           title,
		Artist:          artist,
		Album:           album,
		AlbumID:         albumID,
		ArtistPersonID:  opts.ArtistPersonID,
		TrackNumber:     meta.TrackNumber,
		DurationSeconds: meta.DurationSeconds,
		Genre:           meta.Genre,
		Year:            meta.Year,
		CoverImageID:    coverImageID,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
		Document:        doc,
	}

	if err := s.audioRepo.CreateTrack(ctx, track); err != nil {
		_ = s.docRepo.Delete(ctx, docID)
		_ = os.Remove(destPath)
		return nil, fmt.Errorf("save audio track: %w", err)
	}

	return track, nil
}

func (s *AudioService) saveCoverArt(ctx context.Context, pic *domain.ExtractedCoverImage, album, artist string) (string, error) {
	coverID := uuid.New().String()
	ext := pic.Format
	if ext == "" {
		ext = "jpg"
	}
	if !strings.HasPrefix(ext, ".") {
		ext = "." + ext
	}

	coverFilename := fmt.Sprintf("%s_cover%s", coverID, ext)
	coverPath := filepath.Join(s.uploadBaseDir, "documents", coverFilename)

	if err := os.WriteFile(coverPath, pic.Data, 0644); err != nil {
		return "", fmt.Errorf("write cover file: %w", err)
	}

	variantsDir := filepath.Join(s.uploadBaseDir, "images", "variants")
	variants, w, h, err := s.resizer.ProcessImage(coverPath, variantsDir, coverID)
	if err != nil {
		_ = os.Remove(coverPath)
		return "", fmt.Errorf("process cover variants: %w", err)
	}

	mimeType := pic.MimeType
	if mimeType == "" {
		mimeType = "image/jpeg"
	}

	coverTitle := fmt.Sprintf("Pochette - %s", album)
	if artist != "Artiste inconnu" && artist != "" {
		coverTitle = fmt.Sprintf("Pochette - %s (%s)", album, artist)
	}

	coverDoc := &domain.Document{
		ID:               coverID,
		Title:            coverTitle,
		OriginalFilename: coverFilename,
		FileType:         domain.FileTypeImage,
		MimeType:         mimeType,
		FilePath:         coverPath,
		FileSize:         int64(len(pic.Data)),
		Width:            w,
		Height:           h,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
		Variants:         variants,
	}

	if err := s.docRepo.Create(ctx, coverDoc); err != nil {
		_ = os.Remove(coverPath)
		for _, v := range variants {
			_ = os.Remove(v.FilePath)
		}
		return "", fmt.Errorf("save cover document: %w", err)
	}

	for _, v := range variants {
		_ = s.docRepo.CreateVariant(ctx, &v)
	}

	return coverID, nil
}

// Album operations

func (s *AudioService) CreateAlbum(ctx context.Context, album *domain.MusicAlbum) error {
	if s.albumRepo == nil {
		return fmt.Errorf("album repository not configured")
	}
	if album.ID == "" {
		album.ID = uuid.New().String()
	}
	return s.albumRepo.CreateAlbum(ctx, album)
}

func (s *AudioService) GetAlbum(ctx context.Context, id string) (*domain.MusicAlbum, error) {
	if s.albumRepo == nil {
		return nil, domain.ErrAlbumNotFound
	}
	return s.albumRepo.GetAlbumByID(ctx, id)
}

func (s *AudioService) ListAlbums(ctx context.Context) ([]domain.MusicAlbum, error) {
	if s.albumRepo == nil {
		return nil, nil
	}
	return s.albumRepo.ListAlbums(ctx)
}

func (s *AudioService) ListAlbumsByArtist(ctx context.Context, artistPersonID int64) ([]domain.MusicAlbum, error) {
	if s.albumRepo == nil {
		return nil, nil
	}
	return s.albumRepo.ListAlbumsByArtist(ctx, artistPersonID)
}

func (s *AudioService) UpdateAlbum(ctx context.Context, album *domain.MusicAlbum) error {
	if s.albumRepo == nil {
		return fmt.Errorf("album repository not configured")
	}
	return s.albumRepo.UpdateAlbum(ctx, album)
}

func (s *AudioService) DeleteAlbum(ctx context.Context, id string) error {
	if s.albumRepo == nil {
		return fmt.Errorf("album repository not configured")
	}
	return s.albumRepo.DeleteAlbum(ctx, id)
}

// Track operations

func (s *AudioService) GetTrack(ctx context.Context, id string) (*domain.AudioTrack, error) {
	track, err := s.audioRepo.GetTrackByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if doc, docErr := s.docRepo.GetByID(ctx, track.DocumentID); docErr == nil {
		track.Document = doc
	}
	return track, nil
}

func (s *AudioService) GetTrackByDocumentID(ctx context.Context, docID string) (*domain.AudioTrack, error) {
	track, err := s.audioRepo.GetTrackByDocumentID(ctx, docID)
	if err != nil {
		return nil, err
	}
	if doc, docErr := s.docRepo.GetByID(ctx, track.DocumentID); docErr == nil {
		track.Document = doc
	}
	return track, nil
}

func (s *AudioService) ListTracks(ctx context.Context, kind domain.AudioTrackKind) ([]domain.AudioTrack, error) {
	tracks, err := s.audioRepo.ListTracks(ctx, kind)
	if err != nil {
		return nil, err
	}
	for i := range tracks {
		if doc, docErr := s.docRepo.GetByID(ctx, tracks[i].DocumentID); docErr == nil {
			tracks[i].Document = doc
		}
	}
	return tracks, nil
}

func (s *AudioService) ListTracksByAlbum(ctx context.Context, albumID string) ([]domain.AudioTrack, error) {
	tracks, err := s.audioRepo.ListTracksByAlbum(ctx, albumID)
	if err != nil {
		return nil, err
	}
	for i := range tracks {
		if doc, docErr := s.docRepo.GetByID(ctx, tracks[i].DocumentID); docErr == nil {
			tracks[i].Document = doc
		}
	}
	return tracks, nil
}

func (s *AudioService) ListTracksByArtist(ctx context.Context, artistPersonID int64) ([]domain.AudioTrack, error) {
	tracks, err := s.audioRepo.ListTracksByArtist(ctx, artistPersonID)
	if err != nil {
		return nil, err
	}
	for i := range tracks {
		if doc, docErr := s.docRepo.GetByID(ctx, tracks[i].DocumentID); docErr == nil {
			tracks[i].Document = doc
		}
	}
	return tracks, nil
}

func (s *AudioService) UpdateTrack(ctx context.Context, id string, title, artist, album, albumID string, artistPersonID int64, trackNumber, durationSeconds, year int, genre string, kind domain.AudioTrackKind) (*domain.AudioTrack, error) {
	track, err := s.audioRepo.GetTrackByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if strings.TrimSpace(title) != "" {
		track.Title = strings.TrimSpace(title)
	}
	if strings.TrimSpace(artist) != "" {
		track.Artist = strings.TrimSpace(artist)
	}
	if strings.TrimSpace(album) != "" {
		track.Album = strings.TrimSpace(album)
	}
	track.AlbumID = albumID
	track.ArtistPersonID = artistPersonID
	if trackNumber > 0 {
		track.TrackNumber = trackNumber
	}
	if durationSeconds >= 0 {
		track.DurationSeconds = durationSeconds
	}
	if year > 0 {
		track.Year = year
	}
	if genre != "" {
		track.Genre = strings.TrimSpace(genre)
	}
	if kind.IsValid() {
		track.Kind = kind
	}

	if err := s.audioRepo.UpdateTrack(ctx, track); err != nil {
		return nil, err
	}
	return track, nil
}

func (s *AudioService) DeleteTrack(ctx context.Context, id string) error {
	track, err := s.audioRepo.GetTrackByID(ctx, id)
	if err != nil {
		return err
	}

	// Suppression du document associé et de son fichier
	if err := s.docRepo.Delete(ctx, track.DocumentID); err != nil && !strings.Contains(err.Error(), "introuvable") {
		return fmt.Errorf("delete associated document: %w", err)
	}

	return s.audioRepo.DeleteTrack(ctx, id)
}

// GetAudioStream résout les métadonnées et chemin du fichier pour http.ServeContent
func (s *AudioService) GetAudioStream(ctx context.Context, trackOrDocID string) (filePath string, mimeType string, filename string, updatedAt time.Time, err error) {
	// Vérifier si c'est un track ID
	track, trackErr := s.audioRepo.GetTrackByID(ctx, trackOrDocID)
	var doc *domain.Document
	if trackErr == nil && track != nil {
		doc, err = s.docRepo.GetByID(ctx, track.DocumentID)
	} else {
		// Sinon tester directement comme document ID
		doc, err = s.docRepo.GetByID(ctx, trackOrDocID)
	}
	if err != nil {
		return "", "", "", time.Time{}, err
	}

	if _, statErr := os.Stat(doc.FilePath); statErr != nil {
		return "", "", "", time.Time{}, fmt.Errorf("audio file missing on disk: %w", statErr)
	}

	return doc.FilePath, doc.MimeType, doc.OriginalFilename, doc.UpdatedAt, nil
}

// Hiérarchie de bibliothèque musicale (Artiste -> Albums -> Pistes)

type ArtistMusicGroup struct {
	ArtistPersonID int64
	ArtistName     string
	Albums         []AlbumWithTracks
	Standalone     []domain.AudioTrack
	TotalTracks    int
}

type AlbumWithTracks struct {
	Album  domain.MusicAlbum
	Tracks []domain.AudioTrack
}

func (s *AudioService) GetMusicLibraryHierarchy(ctx context.Context) ([]ArtistMusicGroup, error) {
	musicTracks, err := s.ListTracks(ctx, domain.KindMusic)
	if err != nil {
		return nil, err
	}

	var albums []domain.MusicAlbum
	if s.albumRepo != nil {
		albums, err = s.albumRepo.ListAlbums(ctx)
		if err != nil {
			return nil, err
		}
	}

	albumMap := make(map[string]*AlbumWithTracks)
	for _, a := range albums {
		albumMap[a.ID] = &AlbumWithTracks{
			Album:  a,
			Tracks: make([]domain.AudioTrack, 0),
		}
	}

	// Regroupement des pistes dans les albums ou en standalone
	artistGroupsMap := make(map[string]*ArtistMusicGroup)

	for _, track := range musicTracks {
		artistKey := fmt.Sprintf("p_%d", track.ArtistPersonID)
		if track.ArtistPersonID == 0 {
			artistKey = "name_" + strings.ToLower(track.DisplayArtist())
		}

		group, exists := artistGroupsMap[artistKey]
		if !exists {
			group = &ArtistMusicGroup{
				ArtistPersonID: track.ArtistPersonID,
				ArtistName:     track.DisplayArtist(),
				Albums:         make([]AlbumWithTracks, 0),
				Standalone:     make([]domain.AudioTrack, 0),
			}
			artistGroupsMap[artistKey] = group
		}
		group.TotalTracks++

		if track.AlbumID != "" && albumMap[track.AlbumID] != nil {
			albumMap[track.AlbumID].Tracks = append(albumMap[track.AlbumID].Tracks, track)
		} else {
			group.Standalone = append(group.Standalone, track)
		}
	}

	// Associer chaque album à son groupe artiste
	for _, a := range albums {
		artistKey := fmt.Sprintf("p_%d", a.ArtistPersonID)
		if a.ArtistPersonID == 0 {
			artistKey = "name_" + strings.ToLower(a.DisplayArtist())
		}

		group, exists := artistGroupsMap[artistKey]
		if !exists {
			group = &ArtistMusicGroup{
				ArtistPersonID: a.ArtistPersonID,
				ArtistName:     a.DisplayArtist(),
				Albums:         make([]AlbumWithTracks, 0),
				Standalone:     make([]domain.AudioTrack, 0),
			}
			artistGroupsMap[artistKey] = group
		}
		if awt, ok := albumMap[a.ID]; ok {
			// Trier les pistes de l'album par numéro de piste
			sort.Slice(awt.Tracks, func(i, j int) bool {
				if awt.Tracks[i].TrackNumber == awt.Tracks[j].TrackNumber {
					return awt.Tracks[i].Title < awt.Tracks[j].Title
				}
				return awt.Tracks[i].TrackNumber < awt.Tracks[j].TrackNumber
			})
			group.Albums = append(group.Albums, *awt)
		}
	}

	result := make([]ArtistMusicGroup, 0, len(artistGroupsMap))
	for _, g := range artistGroupsMap {
		// Trier les albums par année décroissante puis titre
		sort.Slice(g.Albums, func(i, j int) bool {
			if g.Albums[i].Album.ReleaseYear == g.Albums[j].Album.ReleaseYear {
				return g.Albums[i].Album.Title < g.Albums[j].Album.Title
			}
			return g.Albums[i].Album.ReleaseYear > g.Albums[j].Album.ReleaseYear
		})
		result = append(result, *g)
	}

	// Trier les groupes d'artistes par nom
	sort.Slice(result, func(i, j int) bool {
		return strings.ToLower(result[i].ArtistName) < strings.ToLower(result[j].ArtistName)
	})

	return result, nil
}

// Pièces jointes audio pour fiches de connaissances

func (s *AudioService) AttachAudioToEntry(ctx context.Context, entryID int64, docID, label string, order int) (*domain.EntryAudioAttachment, error) {
	att := &domain.EntryAudioAttachment{
		ID:           uuid.New().String(),
		EntryID:      entryID,
		DocumentID:   docID,
		Label:        label,
		DisplayOrder: order,
		CreatedAt:    time.Now(),
	}
	if err := s.entryAudioRepo.CreateAttachment(ctx, att); err != nil {
		return nil, err
	}
	return att, nil
}

func (s *AudioService) ListEntryAttachments(ctx context.Context, entryID int64) ([]domain.EntryAudioAttachment, error) {
	return s.entryAudioRepo.ListAttachmentsByEntry(ctx, entryID)
}

func (s *AudioService) RemoveEntryAttachment(ctx context.Context, id string) error {
	return s.entryAudioRepo.DeleteAttachment(ctx, id)
}
