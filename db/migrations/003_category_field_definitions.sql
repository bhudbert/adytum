-- Migration 003: Category Field Definitions
-- Permet de définir des gabarits d'attributs personnalisés par catégorie

CREATE TABLE IF NOT EXISTS category_field_definitions (
    id BIGSERIAL PRIMARY KEY,
    category_id BIGINT NOT NULL REFERENCES metadata_categories(id) ON DELETE CASCADE,
    field_key VARCHAR(50) NOT NULL,
    label VARCHAR(100) NOT NULL,
    field_type VARCHAR(20) NOT NULL, -- 'STRING', 'INT', 'FLOAT', 'BOOLEAN', 'SELECT', 'LONG_TEXT'
    options JSONB DEFAULT '[]'::jsonb,
    is_required BOOLEAN NOT NULL DEFAULT FALSE,
    display_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_category_field_key UNIQUE(category_id, field_key)
);

CREATE INDEX IF NOT EXISTS idx_category_field_order ON category_field_definitions(category_id, display_order);
