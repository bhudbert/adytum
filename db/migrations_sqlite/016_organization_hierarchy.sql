-- Migration 016: Organization Hierarchy and Typing (SQLite)

CREATE TABLE IF NOT EXISTS organizations (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    type TEXT NOT NULL DEFAULT 'COMPANY', -- 'COMPANY', 'SUBSIDIARY', 'DEPARTMENT', 'TEAM', 'OTHER'
    parent_id TEXT REFERENCES organizations(id) ON DELETE SET NULL,
    description TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

-- Si la table a été créée par 013 (INTEGER id), ajouter les colonnes requises
ALTER TABLE organizations ADD COLUMN type TEXT NOT NULL DEFAULT 'COMPANY';
ALTER TABLE organizations ADD COLUMN parent_id TEXT REFERENCES organizations(id) ON DELETE SET NULL;
ALTER TABLE organizations ADD COLUMN deleted_at TIMESTAMP;

CREATE INDEX IF NOT EXISTS idx_organizations_parent ON organizations(parent_id);
CREATE INDEX IF NOT EXISTS idx_organizations_type ON organizations(type);
CREATE INDEX IF NOT EXISTS idx_organizations_updated ON organizations(updated_at);
CREATE INDEX IF NOT EXISTS idx_organizations_deleted ON organizations(deleted_at);
