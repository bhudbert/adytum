-- Migration 022: Harmonize category field definitions columns (PostgreSQL)
ALTER TABLE category_field_definitions ADD COLUMN IF NOT EXISTS field_key VARCHAR(50);
ALTER TABLE category_field_definitions ADD COLUMN IF NOT EXISTS key TEXT;
ALTER TABLE category_field_definitions ADD COLUMN IF NOT EXISTS data_type VARCHAR(32) NOT NULL DEFAULT 'STRING';
ALTER TABLE category_field_definitions ADD COLUMN IF NOT EXISTS field_type VARCHAR(20) NOT NULL DEFAULT 'STRING';
ALTER TABLE category_field_definitions ADD COLUMN IF NOT EXISTS enum_options TEXT NOT NULL DEFAULT '';
ALTER TABLE category_field_definitions ADD COLUMN IF NOT EXISTS options JSONB DEFAULT '[]'::jsonb;
ALTER TABLE category_field_definitions ADD COLUMN IF NOT EXISTS required BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE category_field_definitions ADD COLUMN IF NOT EXISTS is_required BOOLEAN NOT NULL DEFAULT FALSE;

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'category_field_definitions' AND column_name = 'field_type') THEN
        UPDATE category_field_definitions SET data_type = field_type WHERE (data_type IS NULL OR data_type = 'STRING') AND field_type != '';
    END IF;
    IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'category_field_definitions' AND column_name = 'is_required') THEN
        UPDATE category_field_definitions SET required = is_required WHERE required = FALSE AND is_required = TRUE;
    END IF;
    IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'category_field_definitions' AND column_name = 'field_key') THEN
        UPDATE category_field_definitions SET key = field_key WHERE (key IS NULL OR key = '') AND field_key != '';
    END IF;
END $$;
