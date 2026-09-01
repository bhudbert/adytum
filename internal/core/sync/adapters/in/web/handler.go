package web

import (
	"log/slog"
	"net/http"
	"time"

	"adytum/internal/core/sync/application"
	"adytum/internal/core/sync/domain"
	"adytum/internal/view"
)

type pageData struct {
	Title        string
	Page         string
	SyncLogs     []domain.SyncLog
	LatestLog    *domain.SyncLog
	LastSyncedAt time.Time
	SyncConfig   application.SyncConfig
	SyncError    string
	SyncSuccess  string
}

type Handler struct {
	syncService *application.SyncService
	renderer    *view.Renderer
}

func NewHandler(syncService *application.SyncService, renderer *view.Renderer) *Handler {
	return &Handler{
		syncService: syncService,
		renderer:    renderer,
	}
}

func (h *Handler) SettingsSyncPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logs, err := h.syncService.GetRecentLogs(ctx, 30)
	if err != nil {
		slog.Error("failed to get sync logs", "error", err)
	}

	latestLog, _ := h.syncService.GetLatestLog(ctx)
	lastSyncedAt, _ := h.syncService.GetLastSyncedAt(ctx)
	cfg := h.syncService.GetConfig()

	data := pageData{
		Title:        "Adytum - Synchronisation",
		Page:         "settings-sync",
		SyncLogs:     logs,
		LatestLog:    latestLog,
		LastSyncedAt: lastSyncedAt,
		SyncConfig:   cfg,
	}

	if err := h.renderer.Render(w, "home", data); err != nil {
		slog.Error("failed to render settings-sync page", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func (h *Handler) RunSync(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log, err := h.syncService.ExecuteSync(ctx, domain.SyncTypeManual)

	isHTMX := r.Header.Get("HX-Request") == "true"

	if !isHTMX {
		http.Redirect(w, r, "/settings/sync", http.StatusSeeOther)
		return
	}

	// Recharger les données pour le fragment HTMX
	logs, _ := h.syncService.GetRecentLogs(ctx, 30)
	latestLog, _ := h.syncService.GetLatestLog(ctx)
	lastSyncedAt, _ := h.syncService.GetLastSyncedAt(ctx)
	cfg := h.syncService.GetConfig()

	data := pageData{
		Title:        "Adytum - Synchronisation",
		Page:         "settings-sync",
		SyncLogs:     logs,
		LatestLog:    latestLog,
		LastSyncedAt: lastSyncedAt,
		SyncConfig:   cfg,
	}

	if err != nil {
		data.SyncError = err.Error()
	} else if log != nil && log.Status == domain.SyncStatusSuccess {
		data.SyncSuccess = "Synchronisation réussie"
	}

	if err := h.renderer.Render(w, "sync-status-and-logs", data); err != nil {
		slog.Error("failed to render sync-status-and-logs partial", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}
