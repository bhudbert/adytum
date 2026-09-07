-- Migration 013: Organizations and Contacts (PostgreSQL)

-- 1. Table des organisations (Sociétés, Équipes, Groupes)
CREATE TABLE IF NOT EXISTS organizations (
    id BIGSERIAL PRIMARY KEY,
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
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_organizations_name ON organizations(name);
CREATE INDEX IF NOT EXISTS idx_organizations_kind ON organizations(kind);

-- 2. Rattachement des personnes aux organisations & suppression de la contrainte password
ALTER TABLE persons ADD COLUMN IF NOT EXISTS organization_id BIGINT REFERENCES organizations(id) ON DELETE SET NULL;
ALTER TABLE persons ALTER COLUMN password DROP NOT NULL;
CREATE INDEX IF NOT EXISTS idx_persons_organization ON persons(organization_id);
