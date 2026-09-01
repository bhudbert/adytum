-- Migration 005_sync.sql: Tables pour la synchronisation bidirectionnelle (Hub & Spoke / LWW)

CREATE TABLE IF NOT EXISTS sync_logs (
    id VARCHAR(36) PRIMARY KEY,
    synced_at TIMESTAMP WITH TIME ZONE NOT NULL,
    sync_type VARCHAR(20) NOT NULL,          -- 'MANUAL', 'AUTO_PERIODIC', 'STARTUP'
    direction VARCHAR(10) NOT NULL,          -- 'PUSH', 'PULL', 'FULL'
    status VARCHAR(20) NOT NULL,             -- 'SUCCESS', 'FAILED', 'PARTIAL'
    items_sent_count INTEGER NOT NULL DEFAULT 0,
    items_received_count INTEGER NOT NULL DEFAULT 0,
    error_message TEXT,
    duration_ms INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_sync_logs_synced_at ON sync_logs(synced_at DESC);

CREATE TABLE IF NOT EXISTS sync_state (
    key VARCHAR(50) PRIMARY KEY,
    value TEXT NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);
