-- Migration 022: Harmonize category field definitions columns (SQLite)
UPDATE category_field_definitions SET data_type = field_type WHERE (data_type IS NULL OR data_type = 'STRING') AND field_type != '';
UPDATE category_field_definitions SET required = is_required WHERE required = 0 AND is_required = 1;
UPDATE category_field_definitions SET key = field_key WHERE (key IS NULL OR key = '') AND field_key != '';
