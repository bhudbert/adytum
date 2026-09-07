-- Migration 013: Organizations and Contacts (SQLite)

-- 1. Table des organisations (Sociétés, Équipes, Groupes)
CREATE TABLE IF NOT EXISTS organizations (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    kind TEXT NOT NULL DEFAULT 'COMPANY' CHECK (kind IN ('COMPANY', 'TEAM', 'GROUP', 'OTHER')),
    email TEXT NOT NULL DEFAULT '',
    phone TEXT NOT NULL DEFAULT '',
    website TEXT NOT NULL DEFAULT '',
    address_first_line TEXT NOT NULL DEFAULT '',
    address_second_line TEXT NOT NULL DEFAULT '',
    zip_code TEXT NOT NULL DEFAULT '',
    city TEXT NOT NULL DEFAULT '',
    country TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_organizations_name ON organizations(name);
CREATE INDEX IF NOT EXISTS idx_organizations_kind ON organizations(kind);

-- 2. Rattachement des personnes aux organisations
-- Note: SQLite supporte ALTER TABLE ADD COLUMN
ALTER TABLE persons ADD COLUMN organization_id INTEGER REFERENCES organizations(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_persons_organization ON persons(organization_id);
