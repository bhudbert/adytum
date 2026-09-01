-- Migration SQLite 005_sync.sql: Tables pour la synchronisation bidirectionnelle (Hub & Spoke / LWW)

CREATE TABLE IF NOT EXISTS sync_logs (
    id TEXT PRIMARY KEY,
    synced_at DATETIME NOT NULL,
    sync_type TEXT NOT NULL,          -- 'MANUAL', 'AUTO_PERIODIC', 'STARTUP'
    direction TEXT NOT NULL,          -- 'PUSH', 'PULL', 'FULL'
    status TEXT NOT NULL,             -- 'SUCCESS', 'FAILED', 'PARTIAL'
    items_sent_count INTEGER NOT NULL DEFAULT 0,
    items_received_count INTEGER NOT NULL DEFAULT 0,
    error_message TEXT,
    duration_ms INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_sync_logs_synced_at ON sync_logs(synced_at DESC);

CREATE TABLE IF NOT EXISTS sync_state (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
