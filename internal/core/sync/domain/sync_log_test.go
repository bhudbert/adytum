package domain_test

import (
	"errors"
	"testing"
	"time"

	practicaldomain "adytum/internal/core/practical/domain"
	"adytum/internal/core/sync/domain"
)

func TestSyncLog_ValidationAndStateTransitions(t *testing.T) {
	log := domain.NewSyncLog(domain.SyncTypeManual, domain.SyncDirectionFull)
	if err := log.Validate(); err != nil {
		t.Fatalf("expected valid log, got: %v", err)
	}
	if log.Status != domain.SyncStatusSuccess {
		t.Errorf("expected initial status SUCCESS, got: %v", log.Status)
	}

	// Test MarkSuccess
	log.MarkSuccess(10, 5, 250*time.Millisecond)
	if log.ItemsSentCount != 10 || log.ItemsReceivedCount != 5 {
		t.Errorf("expected 10 sent and 5 received, got %d and %d", log.ItemsSentCount, log.ItemsReceivedCount)
	}
	if log.DurationMs < 200 {
		t.Errorf("expected duration >= 200ms, got: %d", log.DurationMs)
	}
	if log.ErrorMessage != "" {
		t.Errorf("expected empty error message, got: %s", log.ErrorMessage)
	}

	// Test MarkFailed
	testErr := errors.New("connection timeout")
	log.MarkFailed(testErr, 500*time.Millisecond)
	if log.Status != domain.SyncStatusFailed {
		t.Errorf("expected status FAILED, got: %v", log.Status)
	}
	if log.ErrorMessage != "connection timeout" {
		t.Errorf("expected error message 'connection timeout', got: %s", log.ErrorMessage)
	}

	// Test Empty ID validation
	log.ID = ""
	if err := log.Validate(); err == nil {
		t.Error("expected error for empty ID, got nil")
	}
}

func TestSyncPayload_TotalItemsCount(t *testing.T) {
	payload := &domain.SyncPayload{
		Timestamp: time.Now().UTC(),
	}
	if payload.TotalItemsCount() != 0 {
		t.Errorf("expected 0 items, got: %d", payload.TotalItemsCount())
	}

	payload.ShoppingItems = make([]practicaldomain.ShoppingItem, 2)
	payload.ShoppingRuns = make([]practicaldomain.ShoppingRun, 1)
	payload.ShoppingRunItems = make([]practicaldomain.ShoppingRunItem, 3)
	if payload.TotalItemsCount() != 6 {
		t.Errorf("expected 6 items, got: %d", payload.TotalItemsCount())
	}

	var nilPayload *domain.SyncPayload
	if nilPayload.TotalItemsCount() != 0 {
		t.Errorf("expected 0 items for nil payload, got: %d", nilPayload.TotalItemsCount())
	}
}
