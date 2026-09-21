-- Migration 020: Person Organizations Temporal Affiliations (SQLite)

CREATE TABLE IF NOT EXISTS person_organizations (
    id TEXT PRIMARY KEY,
    person_id INTEGER NOT NULL REFERENCES persons(id) ON DELETE CASCADE,
    organization_id TEXT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    role_or_title TEXT NOT NULL DEFAULT '',
    context_notes TEXT NOT NULL DEFAULT '',
    start_date TEXT,
    end_date TEXT,
    is_current INTEGER NOT NULL DEFAULT 1,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME
);

CREATE INDEX IF NOT EXISTS idx_person_org_person ON person_organizations(person_id);
CREATE INDEX IF NOT EXISTS idx_person_org_organization ON person_organizations(organization_id);
CREATE INDEX IF NOT EXISTS idx_person_org_current ON person_organizations(is_current);
CREATE INDEX IF NOT EXISTS idx_person_org_deleted ON person_organizations(deleted_at);
