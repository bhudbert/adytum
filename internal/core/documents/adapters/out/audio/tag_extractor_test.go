package audio_test

import (
	"bytes"
	"testing"

	"adytum/internal/core/documents/adapters/out/audio"
)

func TestTagExtractor_EmptyOrUnknown(t *testing.T) {
	extractor := audio.NewTagExtractor()

	// Test avec des données non audio / vides
	buf := bytes.NewReader([]byte("not an audio file"))
	meta, err := extractor.Extract(buf)
	if err != nil {
		t.Fatalf("expected nil error on unknown format, got: %v", err)
	}
	if meta == nil {
		t.Fatal("expected non-nil meta")
	}
	if meta.Title != "" {
		t.Errorf("expected empty title, got: %s", meta.Title)
	}
}
