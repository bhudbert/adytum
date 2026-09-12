-- Migration 019: Classification Hierarchy (Self-referencing parent_id on categories and types for SQLite)

-- 1. metadata_types: ajout de la colonne parent_id et de l'index
ALTER TABLE metadata_types ADD COLUMN parent_id INTEGER REFERENCES metadata_types(id) ON DELETE CASCADE;
CREATE INDEX IF NOT EXISTS idx_metadata_types_parent ON metadata_types(parent_id);

-- 2. metadata_categories: index sur parent_id
CREATE INDEX IF NOT EXISTS idx_metadata_categories_parent ON metadata_categories(parent_id);
