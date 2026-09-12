-- Migration 019: Classification Hierarchy (Self-referencing parent_id on categories and types)

-- 1. metadata_types: ajout de la colonne parent_id et de l'index
ALTER TABLE metadata_types ADD COLUMN IF NOT EXISTS parent_id BIGINT REFERENCES metadata_types(id) ON DELETE CASCADE;
CREATE INDEX IF NOT EXISTS idx_metadata_types_parent ON metadata_types(parent_id);

-- 2. metadata_categories: s'assurer de parent_id, de l'index et de la contrainte ON DELETE CASCADE
ALTER TABLE metadata_categories ADD COLUMN IF NOT EXISTS parent_id BIGINT;
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'metadata_categories_parent_id_fkey'
    ) THEN
        ALTER TABLE metadata_categories DROP CONSTRAINT metadata_categories_parent_id_fkey;
    END IF;
    ALTER TABLE metadata_categories ADD CONSTRAINT metadata_categories_parent_id_fkey
        FOREIGN KEY (parent_id) REFERENCES metadata_categories(id) ON DELETE CASCADE;
EXCEPTION
    WHEN duplicate_object THEN NULL;
END $$;
CREATE INDEX IF NOT EXISTS idx_metadata_categories_parent ON metadata_categories(parent_id);
