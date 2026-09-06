package audio

import (
	"fmt"
	"io"
	"strings"

	"adytum/internal/core/documents/domain"

	"github.com/dhowden/tag"
)

type TagExtractor struct{}

func NewTagExtractor() *TagExtractor {
	return &TagExtractor{}
}

func (e *TagExtractor) Extract(r io.ReadSeeker) (*domain.ExtractedAudioMetadata, error) {
	if _, err := r.Seek(0, io.SeekStart); err != nil {
		return nil, fmt.Errorf("seek audio start: %w", err)
	}

	m, err := tag.ReadFrom(r)
	if err != nil {
		// Tags introuvables ou format brut (ex: WAV sans métadonnées) -> renvoyer des métadonnées vides sans bloquer
		return &domain.ExtractedAudioMetadata{}, nil
	}

	meta := &domain.ExtractedAudioMetadata{
		Title:  strings.TrimSpace(m.Title()),
		Artist: strings.TrimSpace(m.Artist()),
		Album:  strings.TrimSpace(m.Album()),
		Genre:  strings.TrimSpace(m.Genre()),
		Year:   m.Year(),
	}

	trackNum, _ := m.Track()
	meta.TrackNumber = trackNum

	if pic := m.Picture(); pic != nil && len(pic.Data) > 0 {
		meta.CoverImage = &domain.ExtractedCoverImage{
			Data:     pic.Data,
			MimeType: pic.MIMEType,
			Format:   pic.Ext,
		}
	}

	return meta, nil
}
