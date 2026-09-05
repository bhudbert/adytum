package web_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	agendatui "adytum/internal/core/agenda/adapters/in/web"
	agendasqlite "adytum/internal/core/agenda/adapters/out/sqlite"
	agendaapp "adytum/internal/core/agenda/application"
	agendadomain "adytum/internal/core/agenda/domain"
	"adytum/internal/shared/sqlite"
	"adytum/internal/view"
)

func TestGetTimeBlocksJSON_NoTimezoneShift(t *testing.T) {
	ctx := t.Context()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("sqlite open: %v", err)
	}
	defer db.Close()

	if err := sqlite.EnsureAllSchemas(ctx, db); err != nil {
		t.Fatalf("ensure schemas: %v", err)
	}

	repo := agendasqlite.NewTimeBlockRepository(db)
	service := agendaapp.NewTimeBlockService(repo)

	// Créneau de 09:00 à 11:00
	startTime := time.Date(2026, 9, 3, 9, 0, 0, 0, time.UTC)
	endTime := time.Date(2026, 9, 3, 11, 0, 0, 0, time.UTC)

	err = service.Create(ctx, &agendadomain.TimeBlock{
		Title:     "Créneau 9h-11h",
		StartTime: startTime,
		EndTime:   endTime,
	})
	if err != nil {
		t.Fatalf("create timeblock: %v", err)
	}

	renderer, err := view.NewRenderer()
	if err != nil {
		t.Fatalf("view renderer: %v", err)
	}
	handler := agendatui.NewHandler(nil, nil, nil, service, renderer)

	req := httptest.NewRequest(http.MethodGet, "/api/timeblocks", nil)
	rec := httptest.NewRecorder()

	handler.GetTimeBlocksJSON(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var events []struct {
		ID    string `json:"id"`
		Title string `json:"title"`
		Start string `json:"start"`
		End   string `json:"end"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &events); err != nil {
		t.Fatalf("unmarshal events: %v", err)
	}

	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}

	// Doit être "2026-09-03T09:00:00" sans Z ni +02:00
	if events[0].Start != "2026-09-03T09:00:00" {
		t.Errorf("expected start '2026-09-03T09:00:00', got '%s'", events[0].Start)
	}
	if events[0].End != "2026-09-03T11:00:00" {
		t.Errorf("expected end '2026-09-03T11:00:00', got '%s'", events[0].End)
	}
}
