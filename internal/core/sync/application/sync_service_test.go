package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"adytum/internal/core/sync/application"
	"adytum/internal/core/sync/domain"
)

type mockLogRepo struct {
	logs []domain.SyncLog
}

func (m *mockLogRepo) Create(ctx context.Context, log *domain.SyncLog) error {
	m.logs = append([]domain.SyncLog{*log}, m.logs...)
	return nil
}

func (m *mockLogRepo) List(ctx context.Context, limit int) ([]domain.SyncLog, error) {
	if len(m.logs) > limit {
		return m.logs[:limit], nil
	}
	return m.logs, nil
}

func (m *mockLogRepo) GetLatest(ctx context.Context) (*domain.SyncLog, error) {
	if len(m.logs) == 0 {
		return nil, nil
	}
	return &m.logs[0], nil
}

type mockStateRepo struct {
	state map[string]string
}

func newMockStateRepo() *mockStateRepo {
	return &mockStateRepo{state: make(map[string]string)}
}

func (m *mockStateRepo) Get(ctx context.Context, key string) (string, error) {
	return m.state[key], nil
}

func (m *mockStateRepo) Set(ctx context.Context, key, value string) error {
	m.state[key] = value
	return nil
}

func (m *mockStateRepo) GetLastSyncedAt(ctx context.Context) (time.Time, error) {
	val := m.state[domain.StateKeyLastSyncedAt]
	if val == "" {
		return time.Time{}, nil
	}
	return time.Parse(time.RFC3339, val)
}

func (m *mockStateRepo) SetLastSyncedAt(ctx context.Context, t time.Time) error {
	m.state[domain.StateKeyLastSyncedAt] = t.Format(time.RFC3339)
	return nil
}

type mockDataRepo struct {
	exportedPayload *domain.SyncPayload
	appliedCount    int
	applyErr        error
}

func (m *mockDataRepo) ExportChangesSince(ctx context.Context, since time.Time) (*domain.SyncPayload, error) {
	if m.exportedPayload != nil {
		return m.exportedPayload, nil
	}
	return &domain.SyncPayload{Timestamp: time.Now().UTC()}, nil
}

func (m *mockDataRepo) ApplyIncomingChanges(ctx context.Context, payload *domain.SyncPayload) (int, error) {
	if m.applyErr != nil {
		return 0, m.applyErr
	}
	return m.appliedCount, nil
}

type mockHTTPClient struct {
	responsePayload *domain.SyncPayload
	err             error
	hubURL          string
	apiKey          string
}

func (m *mockHTTPClient) PostSync(ctx context.Context, payload *domain.SyncPayload) (*domain.SyncPayload, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.responsePayload, nil
}

func (m *mockHTTPClient) SetHubURL(url string) {
	m.hubURL = url
}

func (m *mockHTTPClient) SetAPIKey(key string) {
	m.apiKey = key
}

func TestSyncService_ProcessHubSync(t *testing.T) {
	ctx := context.Background()
	logRepo := &mockLogRepo{}
	stateRepo := newMockStateRepo()
	dataRepo := &mockDataRepo{appliedCount: 3}
	client := &mockHTTPClient{}
	cfg := application.SyncConfig{Mode: "hub"}

	svc := application.NewSyncService(logRepo, stateRepo, dataRepo, client, cfg)

	clientPayload := &domain.SyncPayload{
		Timestamp: time.Now().UTC().Add(-1 * time.Hour),
		ClientID:  "spoke-1",
	}

	resp, err := svc.ProcessHubSync(ctx, clientPayload)
	if err != nil {
		t.Fatalf("expected successful ProcessHubSync, got: %v", err)
	}
	if resp == nil {
		t.Fatal("expected non-nil response payload")
	}
	if len(logRepo.logs) != 1 {
		t.Fatalf("expected 1 log created on hub, got: %d", len(logRepo.logs))
	}
	if logRepo.logs[0].Status != domain.SyncStatusSuccess {
		t.Errorf("expected log status SUCCESS, got: %s", logRepo.logs[0].Status)
	}
}

func TestSyncService_ExecuteSync_Success(t *testing.T) {
	ctx := context.Background()
	logRepo := &mockLogRepo{}
	stateRepo := newMockStateRepo()
	dataRepo := &mockDataRepo{appliedCount: 5}
	hubTime := time.Now().UTC()
	client := &mockHTTPClient{
		responsePayload: &domain.SyncPayload{
			Timestamp: hubTime,
		},
	}
	cfg := application.SyncConfig{
		HubURL: "http://hub.example.com",
		APIKey: "secret-key",
		Mode:   "client",
	}

	svc := application.NewSyncService(logRepo, stateRepo, dataRepo, client, cfg)

	log, err := svc.ExecuteSync(ctx, domain.SyncTypeManual)
	if err != nil {
		t.Fatalf("expected successful sync, got: %v", err)
	}
	if log.Status != domain.SyncStatusSuccess {
		t.Errorf("expected status SUCCESS, got: %s", log.Status)
	}
	if log.ItemsReceivedCount != 5 {
		t.Errorf("expected 5 items received, got: %d", log.ItemsReceivedCount)
	}

	lastSynced, err := stateRepo.GetLastSyncedAt(ctx)
	if err != nil || lastSynced.IsZero() {
		t.Errorf("expected lastSyncedAt to be set, got: %v", lastSynced)
	}
}

func TestSyncService_ExecuteSync_HubNotConfigured(t *testing.T) {
	ctx := context.Background()
	logRepo := &mockLogRepo{}
	stateRepo := newMockStateRepo()
	dataRepo := &mockDataRepo{}
	client := &mockHTTPClient{}
	cfg := application.SyncConfig{
		HubURL: "", // Pas de hub
		Mode:   "disabled",
	}

	svc := application.NewSyncService(logRepo, stateRepo, dataRepo, client, cfg)

	_, err := svc.ExecuteSync(ctx, domain.SyncTypeManual)
	if err == nil {
		t.Fatal("expected error when HubURL is empty, got nil")
	}
}

func TestSyncService_ExecuteSync_HTTPFailure(t *testing.T) {
	ctx := context.Background()
	logRepo := &mockLogRepo{}
	stateRepo := newMockStateRepo()
	dataRepo := &mockDataRepo{}
	client := &mockHTTPClient{
		err: errors.New("connection refused"),
	}
	cfg := application.SyncConfig{
		HubURL: "http://unreachable-hub.example.com",
		Mode:   "client",
	}

	svc := application.NewSyncService(logRepo, stateRepo, dataRepo, client, cfg)

	log, err := svc.ExecuteSync(ctx, domain.SyncTypeManual)
	if err == nil {
		t.Fatal("expected error on HTTP failure, got nil")
	}
	if log == nil || log.Status != domain.SyncStatusFailed {
		t.Errorf("expected log with status FAILED, got: %v", log)
	}
	if len(logRepo.logs) != 1 {
		t.Fatalf("expected log to be saved in logRepo, got count: %d", len(logRepo.logs))
	}
}
