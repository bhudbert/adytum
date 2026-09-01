package application

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"adytum/internal/core/sync/domain"
)

type SyncHTTPClient interface {
	PostSync(ctx context.Context, payload *domain.SyncPayload) (*domain.SyncPayload, error)
	SetHubURL(url string)
	SetAPIKey(key string)
}

type SyncConfig struct {
	HubURL          string `json:"hub_url"`
	APIKey          string `json:"api_key"`
	Mode            string `json:"mode"`             // "hub", "client", "disabled"
	IntervalMinutes int    `json:"interval_minutes"` // 0 = manual only
}

type SyncService struct {
	logRepo    domain.SyncLogRepository
	stateRepo  domain.SyncStateRepository
	dataRepo   domain.SyncDataRepository
	httpClient SyncHTTPClient

	mu  sync.RWMutex
	cfg SyncConfig
}

func NewSyncService(
	logRepo domain.SyncLogRepository,
	stateRepo domain.SyncStateRepository,
	dataRepo domain.SyncDataRepository,
	httpClient SyncHTTPClient,
	cfg SyncConfig,
) *SyncService {
	return &SyncService{
		logRepo:    logRepo,
		stateRepo:  stateRepo,
		dataRepo:   dataRepo,
		httpClient: httpClient,
		cfg:        cfg,
	}
}

func (s *SyncService) GetConfig() SyncConfig {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cfg
}

func (s *SyncService) UpdateConfig(cfg SyncConfig) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cfg = cfg
	if s.httpClient != nil {
		s.httpClient.SetHubURL(cfg.HubURL)
		s.httpClient.SetAPIKey(cfg.APIKey)
	}
}

func (s *SyncService) GetRecentLogs(ctx context.Context, limit int) ([]domain.SyncLog, error) {
	if limit <= 0 {
		limit = 20
	}
	logs, err := s.logRepo.List(ctx, limit)
	if err != nil {
		return nil, fmt.Errorf("sync service list logs: %w", err)
	}
	return logs, nil
}

func (s *SyncService) GetLatestLog(ctx context.Context) (*domain.SyncLog, error) {
	log, err := s.logRepo.GetLatest(ctx)
	if err != nil {
		return nil, fmt.Errorf("sync service get latest log: %w", err)
	}
	return log, nil
}

func (s *SyncService) GetLastSyncedAt(ctx context.Context) (time.Time, error) {
	t, err := s.stateRepo.GetLastSyncedAt(ctx)
	if err != nil {
		return time.Time{}, fmt.Errorf("sync service get last synced time: %w", err)
	}
	return t, nil
}

// ProcessHubSync traite une requête de synchronisation reçue par le serveur Hub.
func (s *SyncService) ProcessHubSync(ctx context.Context, clientPayload *domain.SyncPayload) (*domain.SyncPayload, error) {
	if clientPayload == nil {
		return nil, errors.New("nil sync payload received")
	}

	start := time.Now()

	// 1. Appliquer les modifications entrantes avec règle LWW
	receivedCount, err := s.dataRepo.ApplyIncomingChanges(ctx, clientPayload)
	if err != nil {
		return nil, fmt.Errorf("hub apply client changes: %w", err)
	}

	// 2. Extraire les modifications du Hub survenues depuis le timestamp du client
	hubPayload, err := s.dataRepo.ExportChangesSince(ctx, clientPayload.Timestamp)
	if err != nil {
		return nil, fmt.Errorf("hub export changes: %w", err)
	}

	// 3. Estampiller le timestamp serveur UTC
	serverTime := time.Now().UTC()
	hubPayload.Timestamp = serverTime

	// 4. Consigner l'échange côté Hub
	log := domain.NewSyncLog(domain.SyncTypeAuto, domain.SyncDirectionFull)
	log.MarkSuccess(hubPayload.TotalItemsCount(), receivedCount, time.Since(start))
	_ = s.logRepo.Create(ctx, log)

	return hubPayload, nil
}

// ExecuteSync exécute une synchronisation complète initiée par une instance Client / Spoke.
func (s *SyncService) ExecuteSync(ctx context.Context, syncType domain.SyncType) (*domain.SyncLog, error) {
	cfg := s.GetConfig()
	if cfg.HubURL == "" {
		return nil, errors.New("l'URL du serveur Hub n'est pas configurée")
	}

	start := time.Now()
	log := domain.NewSyncLog(syncType, domain.SyncDirectionFull)

	// 1. Récupérer l'horodatage de la dernière synchronisation
	lastSyncedAt, err := s.stateRepo.GetLastSyncedAt(ctx)
	if err != nil {
		lastSyncedAt = time.Time{}
	}

	// 2. Exporter les données modifiées localement depuis lastSyncedAt
	localPayload, err := s.dataRepo.ExportChangesSince(ctx, lastSyncedAt)
	if err != nil {
		log.MarkFailed(fmt.Errorf("export local changes: %w", err), time.Since(start))
		_ = s.logRepo.Create(ctx, log)
		return log, err
	}
	localPayload.Timestamp = lastSyncedAt
	sentCount := localPayload.TotalItemsCount()

	// 3. Envoyer la charge utile au Hub distant via le client HTTP
	hubResponse, err := s.httpClient.PostSync(ctx, localPayload)
	if err != nil {
		log.MarkFailed(fmt.Errorf("http sync failed: %w", err), time.Since(start))
		_ = s.logRepo.Create(ctx, log)
		return log, err
	}

	// 4. Appliquer les données reçues du Hub localement avec LWW
	receivedCount, err := s.dataRepo.ApplyIncomingChanges(ctx, hubResponse)
	if err != nil {
		log.MarkFailed(fmt.Errorf("apply hub changes: %w", err), time.Since(start))
		_ = s.logRepo.Create(ctx, log)
		return log, err
	}

	// 5. Mettre à jour l'horodatage de synchronisation avec le temps retourné par le Hub
	if !hubResponse.Timestamp.IsZero() {
		_ = s.stateRepo.SetLastSyncedAt(ctx, hubResponse.Timestamp)
	}

	// 6. Consigner le succès dans le journal
	log.MarkSuccess(sentCount, receivedCount, time.Since(start))
	if err := s.logRepo.Create(ctx, log); err != nil {
		return log, fmt.Errorf("save sync log: %w", err)
	}

	return log, nil
}
