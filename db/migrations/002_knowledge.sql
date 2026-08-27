-- Knowledge Base (fiches d'entités structurées, gabarits de propriétés par catégorie et relations universelles)
CREATE TABLE IF NOT EXISTS knowledge_entries (
    id BIGSERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    category_id BIGINT REFERENCES metadata_categories(id) ON DELETE SET NULL,
    summary TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_knowledge_entries_category ON knowledge_entries(category_id);
CREATE INDEX IF NOT EXISTS idx_knowledge_entries_created_at ON knowledge_entries(created_at DESC);

-- Gabarits d'attributs pré-définis par catégorie
CREATE TABLE IF NOT EXISTS category_field_definitions (
    id BIGSERIAL PRIMARY KEY,
    category_id BIGINT NOT NULL REFERENCES metadata_categories(id) ON DELETE CASCADE,
    key TEXT NOT NULL,
    label TEXT NOT NULL,
    data_type VARCHAR(32) NOT NULL DEFAULT 'STRING',
    enum_options TEXT NOT NULL DEFAULT '',
    required BOOLEAN NOT NULL DEFAULT FALSE,
    display_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_category_field_def_category_key UNIQUE (category_id, key)
);

CREATE INDEX IF NOT EXISTS idx_category_field_definitions_category ON category_field_definitions(category_id, display_order);

-- Valeurs effectives des propriétés associées aux fiches de connaissance
CREATE TABLE IF NOT EXISTS entry_property_values (
    id BIGSERIAL PRIMARY KEY,
    entry_id BIGINT NOT NULL REFERENCES knowledge_entries(id) ON DELETE CASCADE,
    field_definition_id BIGINT REFERENCES category_field_definitions(id) ON DELETE SET NULL,
    key TEXT NOT NULL,
    value TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_entry_property_values_entry_key UNIQUE (entry_id, key)
);

CREATE INDEX IF NOT EXISTS idx_entry_property_values_entry ON entry_property_values(entry_id);

-- Graphe de relations universel (liens intra et inter-domaines)
CREATE TABLE IF NOT EXISTS knowledge_links (
    id BIGSERIAL PRIMARY KEY,
    source_id BIGINT NOT NULL REFERENCES knowledge_entries(id) ON DELETE CASCADE,
    target_type VARCHAR(64) NOT NULL DEFAULT 'knowledge_entry',
    target_id BIGINT NOT NULL,
    relation_type VARCHAR(64) NOT NULL,
    notes TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_knowledge_links_source ON knowledge_links(source_id);
CREATE INDEX IF NOT EXISTS idx_knowledge_links_target ON knowledge_links(target_type, target_id);
