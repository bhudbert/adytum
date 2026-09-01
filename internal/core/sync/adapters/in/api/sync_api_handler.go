package api

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"adytum/internal/core/sync/application"
	"adytum/internal/core/sync/domain"
)

type APIHandler struct {
	syncService *application.SyncService
}

func NewAPIHandler(syncService *application.SyncService) *APIHandler {
	return &APIHandler{
		syncService: syncService,
	}
}

func (h *APIHandler) SyncEndpoint(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	cfg := h.syncService.GetConfig()
	if cfg.APIKey != "" {
		apiKey := r.Header.Get("X-API-Key")
		if apiKey == "" {
			authHeader := r.Header.Get("Authorization")
			if strings.HasPrefix(authHeader, "Bearer ") {
				apiKey = strings.TrimPrefix(authHeader, "Bearer ")
			}
		}
		if apiKey != cfg.APIKey {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "Clé API invalide ou absente"})
			return
		}
	}

	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Impossible de lire le corps de la requête"})
		return
	}

	var clientPayload domain.SyncPayload
	if err := json.Unmarshal(bodyBytes, &clientPayload); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "JSON payload invalide: " + err.Error()})
		return
	}

	hubResponse, err := h.syncService.ProcessHubSync(r.Context(), &clientPayload)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Erreur de synchronisation Hub: " + err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(hubResponse)
}

func (h *APIHandler) StatusEndpoint(w http.ResponseWriter, r *http.Request) {
	cfg := h.syncService.GetConfig()
	latestLog, _ := h.syncService.GetLatestLog(r.Context())
	lastSyncedAt, _ := h.syncService.GetLastSyncedAt(r.Context())

	status := map[string]any{
		"server_time":    time.Now().UTC(),
		"mode":           cfg.Mode,
		"hub_configured": cfg.HubURL != "",
		"last_synced_at": lastSyncedAt,
		"latest_log":     latestLog,
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(status)
}
