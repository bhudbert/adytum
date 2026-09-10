-- Migration 016: Organization Hierarchy and Typing (PostgreSQL)

-- 1. Création de la table si elle n'existe pas encore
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

-- 2. Évolution de schéma si la table existait déjà avec un ID numérique
DO $$
BEGIN
    -- Si la colonne ID est numérique, convertir en TEXT ainsi que la clé étrangère dans persons
    IF EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_name = 'organizations' AND column_name = 'id' AND data_type IN ('bigint', 'integer')
    ) THEN
        ALTER TABLE persons DROP CONSTRAINT IF EXISTS persons_organization_id_fkey;
        ALTER TABLE organizations ALTER COLUMN id TYPE TEXT;
        ALTER TABLE persons ALTER COLUMN organization_id TYPE TEXT;
        ALTER TABLE persons ADD CONSTRAINT persons_organization_id_fkey FOREIGN KEY (organization_id) REFERENCES organizations(id) ON DELETE SET NULL;
    END IF;
END $$;

-- 3. Ajout des colonnes hiérarchiques et de typage si manquantes
ALTER TABLE organizations ADD COLUMN IF NOT EXISTS type TEXT NOT NULL DEFAULT 'COMPANY';
ALTER TABLE organizations ADD COLUMN IF NOT EXISTS parent_id TEXT REFERENCES organizations(id) ON DELETE SET NULL;
ALTER TABLE organizations ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMP;

-- 4. Migration des anciennes valeurs 'kind' vers 'type' si applicable
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_name = 'organizations' AND column_name = 'kind'
    ) THEN
        UPDATE organizations SET type = kind WHERE kind IS NOT NULL AND (type IS NULL OR type = 'COMPANY');
    END IF;
END $$;

-- 5. Index pour les recherches hiérarchiques et le filtrage
CREATE INDEX IF NOT EXISTS idx_organizations_parent ON organizations(parent_id);
CREATE INDEX IF NOT EXISTS idx_organizations_type ON organizations(type);
CREATE INDEX IF NOT EXISTS idx_organizations_updated ON organizations(updated_at);
CREATE INDEX IF NOT EXISTS idx_organizations_deleted ON organizations(deleted_at);
