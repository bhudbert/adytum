package web_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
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

func TestMoveTimeBlockJSON(t *testing.T) {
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

	tb := &agendadomain.TimeBlock{
		Title:       "Rendez-vous test",
		Description: "Détails RDV",
		StartTime:   time.Date(2026, 10, 10, 10, 0, 0, 0, time.UTC),
		EndTime:     time.Date(2026, 10, 10, 11, 0, 0, 0, time.UTC),
		IsAllDay:    false,
	}
	if err := service.Create(ctx, tb); err != nil {
		t.Fatalf("create timeblock: %v", err)
	}

	renderer, err := view.NewRenderer()
	if err != nil {
		t.Fatalf("view renderer: %v", err)
	}
	handler := agendatui.NewHandler(nil, nil, nil, service, renderer)

	t.Run("Move and Resize Timed Event", func(t *testing.T) {
		payload := `{"start":"2026-10-11T14:30:00","end":"2026-10-11T16:00:00","allDay":false}`
		req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/timeblocks/%d/move", tb.ID), strings.NewReader(payload))
		req.SetPathValue("id", fmt.Sprintf("%d", tb.ID))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()

		handler.MoveTimeBlockJSON(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}

		updated, err := service.GetByID(ctx, tb.ID)
		if err != nil {
			t.Fatalf("get updated tb: %v", err)
		}
		if updated.Title != "Rendez-vous test" {
			t.Errorf("title should be preserved, got %q", updated.Title)
		}
		if updated.Description != "Détails RDV" {
			t.Errorf("description should be preserved, got %q", updated.Description)
		}
		if updated.StartTime.Format("2006-01-02T15:04:05") != "2026-10-11T14:30:00" {
			t.Errorf("expected start '2026-10-11T14:30:00', got %v", updated.StartTime)
		}
		if updated.EndTime.Format("2006-01-02T15:04:05") != "2026-10-11T16:00:00" {
			t.Errorf("expected end '2026-10-11T16:00:00', got %v", updated.EndTime)
		}
		if updated.IsAllDay {
			t.Error("expected IsAllDay to be false")
		}
	})

	t.Run("Switch to AllDay Event", func(t *testing.T) {
		payload := `{"start":"2026-10-12","end":"2026-10-13","allDay":true}`
		req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/timeblocks/%d/move", tb.ID), strings.NewReader(payload))
		req.SetPathValue("id", fmt.Sprintf("%d", tb.ID))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()

		handler.MoveTimeBlockJSON(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}

		updated, err := service.GetByID(ctx, tb.ID)
		if err != nil {
			t.Fatalf("get updated tb: %v", err)
		}
		if !updated.IsAllDay {
			t.Error("expected IsAllDay to be true")
		}
		if updated.StartTime.Format("2006-01-02") != "2026-10-12" {
			t.Errorf("expected start date '2026-10-12', got %v", updated.StartTime)
		}
	})

	t.Run("NotFound for invalid ID", func(t *testing.T) {
		payload := `{"start":"2026-10-12","end":"2026-10-13","allDay":true}`
		req := httptest.NewRequest(http.MethodPost, "/api/timeblocks/9999/move", strings.NewReader(payload))
		req.SetPathValue("id", "9999")
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()

		handler.MoveTimeBlockJSON(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected 404, got %d", rec.Code)
		}
	})
}

func TestTimeBlockNewPage_PrefillAndHTMX(t *testing.T) {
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

	renderer, err := view.NewRenderer()
	if err != nil {
		t.Fatalf("view renderer: %v", err)
	}
	handler := agendatui.NewHandler(nil, nil, nil, service, renderer)

	t.Run("HTMX request with start query parameter", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/agenda/events/new?start=2026-10-27T14:15:00", nil)
		req.Header.Set("HX-Request", "true")
		rec := httptest.NewRecorder()

		handler.TimeBlockNewPage(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}

		body := rec.Body.String()
		// Must render the timeblock-form partial with prefilled start_time and 15-minute selector
		if !strings.Contains(body, `value="2026-10-27T14:15"`) {
			t.Errorf("expected body to contain prefilled start_time 2026-10-27T14:15, got: %s", body)
		}
		if !strings.Contains(body, `step="900"`) {
			t.Errorf("expected body to contain step=\"900\" for quarter-hour selection")
		}
		if !strings.Contains(body, `max-w-[325px]`) {
			t.Errorf("expected body to contain max-w-[325px] for aligned datepicker width")
		}
	})

	t.Run("CreateTimeBlock from agenda redirects to agenda", func(t *testing.T) {
		form := "title=Consultation+Patient&start_time=2026-10-27T14:15&end_time=2026-10-27T15:00"
		req := httptest.NewRequest(http.MethodPost, "/timeblocks", strings.NewReader(form))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Referer", "http://localhost:8080/agenda")
		req.Header.Set("HX-Request", "true")
		rec := httptest.NewRecorder()

		handler.CreateTimeBlock(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}
		if rec.Header().Get("HX-Redirect") != "/agenda" {
			t.Errorf("expected HX-Redirect to /agenda, got %q", rec.Header().Get("HX-Redirect"))
		}
	})
}


