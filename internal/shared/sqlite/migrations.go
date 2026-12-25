package sqlite

import (
	"context"
	"database/sql"
	"fmt"
)

// EnsureAllSchemas initialise l'ensemble des schémas SQLite pour tous les modules.
func EnsureAllSchemas(ctx context.Context, db *sql.DB) error {
	const schema = `
CREATE TABLE IF NOT EXISTS metadata_types (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    parent_id INTEGER REFERENCES metadata_types(id) ON DELETE CASCADE,
    name TEXT NOT NULL UNIQUE,
    description TEXT,
    applicable_entity_types TEXT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_metadata_types_parent ON metadata_types(parent_id);

CREATE TABLE IF NOT EXISTS metadata_categories (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    parent_id INTEGER REFERENCES metadata_categories(id) ON DELETE CASCADE,
    name TEXT NOT NULL UNIQUE,
    description TEXT,
    applicable_entity_types TEXT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_metadata_categories_parent ON metadata_categories(parent_id);

CREATE TABLE IF NOT EXISTS category_field_definitions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    category_id INTEGER NOT NULL REFERENCES metadata_categories(id) ON DELETE CASCADE,
    field_key TEXT NOT NULL,
    label TEXT NOT NULL,
    field_type TEXT NOT NULL,
    options TEXT DEFAULT '[]',
    is_required INTEGER NOT NULL DEFAULT 0,
    display_order INTEGER NOT NULL DEFAULT 0,
    key TEXT,
    data_type TEXT DEFAULT 'STRING',
    enum_options TEXT DEFAULT '',
    required INTEGER DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uq_category_field_key UNIQUE(category_id, field_key)
);

CREATE INDEX IF NOT EXISTS idx_category_field_order ON category_field_definitions(category_id, display_order);

CREATE TABLE IF NOT EXISTS metadata_tags (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE,
    description TEXT,
    applicable_entity_types TEXT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS entity_tag_associations (
    entity_type TEXT NOT NULL,
    entity_id INTEGER NOT NULL,
    tag_id INTEGER NOT NULL REFERENCES metadata_tags(id) ON DELETE CASCADE,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (entity_type, entity_id, tag_id)
);

CREATE TABLE IF NOT EXISTS projects (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    description TEXT,
    type_id INTEGER REFERENCES metadata_types(id) ON DELETE SET NULL,
    category_id INTEGER REFERENCES metadata_categories(id) ON DELETE SET NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS tasks (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL,
    project_id INTEGER REFERENCES projects(id) ON DELETE CASCADE,
    type_id INTEGER REFERENCES metadata_types(id) ON DELETE SET NULL,
    category_id INTEGER REFERENCES metadata_categories(id) ON DELETE SET NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS organizations (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    type TEXT NOT NULL DEFAULT 'COMPANY',
    parent_id TEXT REFERENCES organizations(id) ON DELETE SET NULL,
    kind TEXT DEFAULT 'COMPANY',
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
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME
);

CREATE INDEX IF NOT EXISTS idx_organizations_name ON organizations(name);
CREATE INDEX IF NOT EXISTS idx_organizations_parent ON organizations(parent_id);
CREATE INDEX IF NOT EXISTS idx_organizations_type ON organizations(type);
CREATE INDEX IF NOT EXISTS idx_organizations_updated ON organizations(updated_at);
CREATE INDEX IF NOT EXISTS idx_organizations_deleted ON organizations(deleted_at);

CREATE TABLE IF NOT EXISTS persons (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    first_name TEXT NOT NULL,
    last_name TEXT NOT NULL,
    nickname TEXT NOT NULL,
    birth_date TEXT NOT NULL,
    email TEXT NOT NULL UNIQUE,
    tel TEXT NOT NULL,
    adress_first_line TEXT NOT NULL,
    adress_second_line TEXT NOT NULL,
    zip_code TEXT NOT NULL,
    city TEXT NOT NULL,
    country TEXT NOT NULL,
    password TEXT NOT NULL DEFAULT '',
    organization_id TEXT REFERENCES organizations(id) ON DELETE SET NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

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
CREATE INDEX IF NOT EXISTS idx_person_org_org ON person_organizations(organization_id);
CREATE INDEX IF NOT EXISTS idx_person_org_current ON person_organizations(is_current);
CREATE INDEX IF NOT EXISTS idx_person_org_deleted ON person_organizations(deleted_at);

CREATE TABLE IF NOT EXISTS time_blocks (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    start_time DATETIME NOT NULL,
    end_time DATETIME NOT NULL,
    is_all_day INTEGER NOT NULL DEFAULT 0,
    is_completed INTEGER NOT NULL DEFAULT 0,
    project_id INTEGER REFERENCES projects(id) ON DELETE SET NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS time_block_persons (
    time_block_id INTEGER NOT NULL REFERENCES time_blocks(id) ON DELETE CASCADE,
    person_id INTEGER NOT NULL REFERENCES persons(id) ON DELETE CASCADE,
    PRIMARY KEY (time_block_id, person_id)
);

CREATE TABLE IF NOT EXISTS notes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    category_id INTEGER REFERENCES metadata_categories(id) ON DELETE SET NULL,
    type_id INTEGER REFERENCES metadata_types(id) ON DELETE SET NULL,
    title TEXT NOT NULL,
    slug TEXT UNIQUE,
    summary TEXT NOT NULL DEFAULT '',
    content_markdown TEXT NOT NULL DEFAULT '',
    entry_type TEXT NOT NULL DEFAULT 'SPEC_SHEET',
    is_published INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_notes_category ON notes(category_id);
CREATE INDEX IF NOT EXISTS idx_notes_slug ON notes(slug);
CREATE INDEX IF NOT EXISTS idx_notes_type ON notes(entry_type);

CREATE TABLE IF NOT EXISTS note_property_values (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    note_id INTEGER NOT NULL REFERENCES notes(id) ON DELETE CASCADE,
    field_definition_id INTEGER REFERENCES category_field_definitions(id) ON DELETE SET NULL,
    key TEXT NOT NULL,
    value TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uq_note_prop_key UNIQUE(note_id, key)
);

CREATE INDEX IF NOT EXISTS idx_npv_note ON note_property_values(note_id);

CREATE TABLE IF NOT EXISTS note_links (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    source_id INTEGER NOT NULL REFERENCES notes(id) ON DELETE CASCADE,
    target_type TEXT NOT NULL DEFAULT 'note',
    target_id INTEGER NOT NULL,
    relation_type TEXT NOT NULL,
    notes TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_nl_source ON note_links(source_id);
CREATE INDEX IF NOT EXISTS idx_nl_target ON note_links(target_type, target_id);

CREATE TABLE IF NOT EXISTS course_structures (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    course_id INTEGER NOT NULL REFERENCES notes(id) ON DELETE CASCADE,
    chapter_entry_id INTEGER NOT NULL REFERENCES notes(id) ON DELETE CASCADE,
    section_title TEXT NOT NULL DEFAULT 'Général',
    chapter_order INTEGER NOT NULL DEFAULT 1,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uq_course_chapter UNIQUE(course_id, chapter_entry_id)
);

CREATE INDEX IF NOT EXISTS idx_cs_course_order ON course_structures(course_id, chapter_order);

CREATE TABLE IF NOT EXISTS knowledge_domains (
    id TEXT PRIMARY KEY,
    parent_id TEXT REFERENCES knowledge_domains(id) ON DELETE SET NULL,
    title TEXT NOT NULL,
    slug TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    color TEXT NOT NULL DEFAULT '#4f46e5',
    icon TEXT NOT NULL DEFAULT '',
    icon_tone TEXT NOT NULL DEFAULT 'light',
    display_order INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME
);

CREATE INDEX IF NOT EXISTS idx_kd_parent ON knowledge_domains(parent_id);
CREATE INDEX IF NOT EXISTS idx_kd_order ON knowledge_domains(display_order, title);
CREATE INDEX IF NOT EXISTS idx_kd_deleted ON knowledge_domains(deleted_at);

CREATE TABLE IF NOT EXISTS knowledge_entries (
    id TEXT PRIMARY KEY,
    category_id INTEGER REFERENCES metadata_categories(id) ON DELETE SET NULL,
    domain_id TEXT REFERENCES knowledge_domains(id) ON DELETE SET NULL,
    type_id INTEGER REFERENCES metadata_types(id) ON DELETE SET NULL,
    status TEXT NOT NULL DEFAULT 'DRAFT',
    title TEXT NOT NULL,
    slug TEXT,
    summary TEXT NOT NULL DEFAULT '',
    content_markdown TEXT NOT NULL DEFAULT '',
    entry_type TEXT NOT NULL DEFAULT 'PAGE',
    is_published INTEGER NOT NULL DEFAULT 0,
    display_order INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME
);

CREATE INDEX IF NOT EXISTS idx_ke_category ON knowledge_entries(category_id);
CREATE INDEX IF NOT EXISTS idx_ke_slug ON knowledge_entries(slug);
CREATE INDEX IF NOT EXISTS idx_ke_type ON knowledge_entries(entry_type);
CREATE INDEX IF NOT EXISTS idx_ke_type_id ON knowledge_entries(type_id);
CREATE INDEX IF NOT EXISTS idx_ke_status ON knowledge_entries(status);

CREATE TABLE IF NOT EXISTS knowledge_entry_tags (
    entry_id TEXT NOT NULL REFERENCES knowledge_entries(id) ON DELETE CASCADE,
    tag_id INTEGER NOT NULL REFERENCES metadata_tags(id) ON DELETE CASCADE,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (entry_id, tag_id)
);

CREATE INDEX IF NOT EXISTS idx_ket_tag_id ON knowledge_entry_tags(tag_id);

CREATE TABLE IF NOT EXISTS knowledge_hierarchies (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    parent_entry_id TEXT NOT NULL REFERENCES knowledge_entries(id) ON DELETE CASCADE,
    parent_id TEXT REFERENCES knowledge_entries(id) ON DELETE CASCADE,
    child_entry_id TEXT NOT NULL REFERENCES knowledge_entries(id) ON DELETE CASCADE,
    display_order INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uq_knowledge_hierarchy UNIQUE (parent_entry_id, child_entry_id)
);

CREATE INDEX IF NOT EXISTS idx_kh_parent_order ON knowledge_hierarchies(parent_entry_id, display_order);
CREATE INDEX IF NOT EXISTS idx_kh_course_parent_order ON knowledge_hierarchies(parent_entry_id, parent_id, display_order);
CREATE INDEX IF NOT EXISTS idx_kh_child ON knowledge_hierarchies(child_entry_id);

CREATE TABLE IF NOT EXISTS sync_logs (
    id TEXT PRIMARY KEY,
    synced_at DATETIME NOT NULL,
    sync_type TEXT NOT NULL,
    direction TEXT NOT NULL,
    status TEXT NOT NULL,
    items_sent_count INTEGER NOT NULL DEFAULT 0,
    items_received_count INTEGER NOT NULL DEFAULT 0,
    error_message TEXT,
    duration_ms INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_sync_logs_synced_at ON sync_logs(synced_at DESC);

CREATE TABLE IF NOT EXISTS sync_state (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS revision_subjects (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    color TEXT NOT NULL DEFAULT '#4f46e5',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME NULL
);

CREATE INDEX IF NOT EXISTS idx_rs_deleted_at ON revision_subjects(deleted_at);
CREATE INDEX IF NOT EXISTS idx_rs_created_at ON revision_subjects(created_at DESC);

CREATE TABLE IF NOT EXISTS revision_cards (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    subject_id INTEGER REFERENCES revision_subjects(id) ON DELETE CASCADE,
    book_id TEXT REFERENCES knowledge_entries(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    format TEXT NOT NULL DEFAULT 'TWO_STEPS',
    step1_content TEXT NOT NULL DEFAULT '',
    step2_content TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME NULL
);

CREATE TABLE IF NOT EXISTS shopping_items (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    default_category TEXT NOT NULL DEFAULT 'Divers',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_shopping_items_name_lower ON shopping_items (LOWER(TRIM(name)));

CREATE TABLE IF NOT EXISTS shopping_runs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    status TEXT NOT NULL DEFAULT 'PENDING',
    completed_at DATETIME,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_shopping_runs_status ON shopping_runs (status);

CREATE TABLE IF NOT EXISTS shopping_run_items (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    run_id INTEGER NOT NULL REFERENCES shopping_runs(id) ON DELETE CASCADE,
    item_id INTEGER NOT NULL REFERENCES shopping_items(id) ON DELETE CASCADE,
    item_name TEXT NOT NULL,
    category TEXT NOT NULL DEFAULT 'Divers',
    quantity INTEGER NOT NULL DEFAULT 1,
    notes TEXT NOT NULL DEFAULT '',
    is_checked INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_shopping_run_items_run_id ON shopping_run_items (run_id);
CREATE INDEX IF NOT EXISTS idx_shopping_run_items_item_id ON shopping_run_items (item_id);

CREATE TABLE IF NOT EXISTS image_galleries (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT,
    category_id INTEGER REFERENCES metadata_categories(id) ON DELETE SET NULL,
    cover_image_id TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME
);

CREATE TABLE IF NOT EXISTS documents (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    original_filename TEXT NOT NULL,
    file_type TEXT NOT NULL CHECK (file_type IN ('IMAGE', 'PDF', 'AUDIO')),
    mime_type TEXT NOT NULL,
    file_path TEXT NOT NULL,
    file_size INTEGER NOT NULL,
    width INTEGER,
    height INTEGER,
    description TEXT,
    category_id INTEGER REFERENCES metadata_categories(id) ON DELETE SET NULL,
    gallery_id TEXT REFERENCES image_galleries(id) ON DELETE SET NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME
);

CREATE TABLE IF NOT EXISTS document_variants (
    id TEXT PRIMARY KEY,
    document_id TEXT NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    variant_type TEXT NOT NULL CHECK (variant_type IN ('THUMB', 'MEDIUM', 'ORIGINAL')),
    file_path TEXT NOT NULL,
    file_size INTEGER NOT NULL,
    width INTEGER NOT NULL,
    height INTEGER NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_documents_type ON documents(file_type);
CREATE INDEX IF NOT EXISTS idx_documents_category ON documents(category_id);
CREATE INDEX IF NOT EXISTS idx_doc_variants_doc_id ON document_variants(document_id);
CREATE INDEX IF NOT EXISTS idx_image_galleries_cat ON image_galleries(category_id);

CREATE TABLE IF NOT EXISTS music_albums (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    artist_person_id INTEGER REFERENCES persons(id) ON DELETE SET NULL,
    release_year INTEGER,
    genre TEXT,
    cover_image_id TEXT REFERENCES documents(id) ON DELETE SET NULL,
    description TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_albums_artist ON music_albums(artist_person_id);
CREATE INDEX IF NOT EXISTS idx_albums_title ON music_albums(title);

CREATE TABLE IF NOT EXISTS audio_tracks (
    id TEXT PRIMARY KEY,
    document_id TEXT NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    kind TEXT NOT NULL DEFAULT 'MUSIC' CHECK (kind IN ('GENERIC_AUDIO', 'MUSIC')),
    title TEXT NOT NULL,
    artist TEXT NOT NULL DEFAULT 'Artiste inconnu',
    album TEXT NOT NULL DEFAULT 'Album inconnu',
    album_id TEXT REFERENCES music_albums(id) ON DELETE SET NULL,
    artist_person_id INTEGER REFERENCES persons(id) ON DELETE SET NULL,
    track_number INTEGER,
    duration_seconds INTEGER NOT NULL DEFAULT 0,
    genre TEXT,
    year INTEGER,
    cover_image_id TEXT REFERENCES documents(id) ON DELETE SET NULL,
    is_music INTEGER NOT NULL DEFAULT 1,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_audio_tracks_doc ON audio_tracks(document_id);
CREATE INDEX IF NOT EXISTS idx_audio_tracks_artist ON audio_tracks(artist);
CREATE INDEX IF NOT EXISTS idx_audio_tracks_album ON audio_tracks(album);
CREATE INDEX IF NOT EXISTS idx_audio_tracks_kind ON audio_tracks(kind);
CREATE INDEX IF NOT EXISTS idx_audio_tracks_album_id ON audio_tracks(album_id);
CREATE INDEX IF NOT EXISTS idx_audio_tracks_artist_id ON audio_tracks(artist_person_id);

CREATE TABLE IF NOT EXISTS entry_audio_attachments (
    id TEXT PRIMARY KEY,
    entry_id INTEGER NOT NULL REFERENCES notes(id) ON DELETE CASCADE,
    document_id TEXT NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    label TEXT NOT NULL,
    display_order INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_entry_audio ON entry_audio_attachments(entry_id);

CREATE TABLE IF NOT EXISTS user_accounts (
    id TEXT PRIMARY KEY,
    username TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS authorized_devices (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    device_key_hash TEXT NOT NULL,
    is_trusted BOOLEAN NOT NULL DEFAULT 1,
    last_seen_at DATETIME,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS user_sessions (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES user_accounts(id) ON DELETE CASCADE,
    device_id TEXT REFERENCES authorized_devices(id) ON DELETE SET NULL,
    expires_at DATETIME NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON user_sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_sessions_expires_at ON user_sessions(expires_at);
CREATE INDEX IF NOT EXISTS idx_devices_key_hash ON authorized_devices(device_key_hash);
`
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("ensure all sqlite schemas: %w", err)
	}
	_, _ = db.ExecContext(ctx, "ALTER TABLE time_blocks ADD COLUMN is_all_day INTEGER NOT NULL DEFAULT 0;")
	_, _ = db.ExecContext(ctx, "ALTER TABLE time_blocks ADD COLUMN is_completed INTEGER NOT NULL DEFAULT 0;")
	_, _ = db.ExecContext(ctx, "ALTER TABLE notes ADD COLUMN type_id INTEGER REFERENCES metadata_types(id) ON DELETE SET NULL;")
	_, _ = db.ExecContext(ctx, "CREATE INDEX IF NOT EXISTS idx_notes_type_id ON notes(type_id);")
	_, _ = db.ExecContext(ctx, "ALTER TABLE documents ADD COLUMN gallery_id TEXT REFERENCES image_galleries(id) ON DELETE SET NULL;")
	_, _ = db.ExecContext(ctx, "CREATE INDEX IF NOT EXISTS idx_documents_gallery ON documents(gallery_id);")
	_, _ = db.ExecContext(ctx, "ALTER TABLE audio_tracks ADD COLUMN kind TEXT NOT NULL DEFAULT 'MUSIC' CHECK (kind IN ('GENERIC_AUDIO', 'MUSIC'));")
	_, _ = db.ExecContext(ctx, "ALTER TABLE audio_tracks ADD COLUMN album_id TEXT REFERENCES music_albums(id) ON DELETE SET NULL;")
	_, _ = db.ExecContext(ctx, "ALTER TABLE audio_tracks ADD COLUMN artist_person_id INTEGER REFERENCES persons(id) ON DELETE SET NULL;")
	_, _ = db.ExecContext(ctx, "CREATE INDEX IF NOT EXISTS idx_audio_tracks_kind ON audio_tracks(kind);")
	_, _ = db.ExecContext(ctx, "CREATE INDEX IF NOT EXISTS idx_audio_tracks_album_id ON audio_tracks(album_id);")
	_, _ = db.ExecContext(ctx, "CREATE INDEX IF NOT EXISTS idx_audio_tracks_artist_id ON audio_tracks(artist_person_id);")
	_, _ = db.ExecContext(ctx, "ALTER TABLE persons ADD COLUMN organization_id INTEGER REFERENCES organizations(id) ON DELETE SET NULL;")
	_, _ = db.ExecContext(ctx, "CREATE INDEX IF NOT EXISTS idx_persons_organization ON persons(organization_id);")
	_, _ = db.ExecContext(ctx, "ALTER TABLE organizations ADD COLUMN type TEXT NOT NULL DEFAULT 'COMPANY';")
	_, _ = db.ExecContext(ctx, "ALTER TABLE organizations ADD COLUMN parent_id TEXT REFERENCES organizations(id) ON DELETE SET NULL;")
	_, _ = db.ExecContext(ctx, "ALTER TABLE organizations ADD COLUMN deleted_at DATETIME;")
	_, _ = db.ExecContext(ctx, "ALTER TABLE metadata_categories ADD COLUMN parent_id INTEGER REFERENCES metadata_categories(id) ON DELETE SET NULL;")
	_, _ = db.ExecContext(ctx, "CREATE INDEX IF NOT EXISTS idx_metadata_categories_parent ON metadata_categories(parent_id);")
	_, _ = db.ExecContext(ctx, "ALTER TABLE knowledge_hierarchies ADD COLUMN parent_id TEXT REFERENCES knowledge_entries(id) ON DELETE CASCADE;")
	_, _ = db.ExecContext(ctx, "CREATE INDEX IF NOT EXISTS idx_kh_course_parent_order ON knowledge_hierarchies(parent_entry_id, parent_id, display_order);")
	_, _ = db.ExecContext(ctx, "ALTER TABLE knowledge_domains ADD COLUMN parent_id TEXT REFERENCES knowledge_domains(id) ON DELETE SET NULL;")
	_, _ = db.ExecContext(ctx, "ALTER TABLE knowledge_domains ADD COLUMN icon TEXT NOT NULL DEFAULT '';")
	_, _ = db.ExecContext(ctx, "ALTER TABLE knowledge_domains ADD COLUMN icon_tone TEXT NOT NULL DEFAULT 'light';")
	_, _ = db.ExecContext(ctx, "ALTER TABLE knowledge_entries ADD COLUMN domain_id TEXT REFERENCES knowledge_domains(id) ON DELETE SET NULL;")
	_, _ = db.ExecContext(ctx, "ALTER TABLE knowledge_entries ADD COLUMN display_order INTEGER NOT NULL DEFAULT 0;")
	_, _ = db.ExecContext(ctx, "CREATE INDEX IF NOT EXISTS idx_ke_domain ON knowledge_entries(domain_id);")
	_, _ = db.ExecContext(ctx, "ALTER TABLE revision_cards ADD COLUMN book_id TEXT REFERENCES knowledge_entries(id) ON DELETE CASCADE;")
	_, _ = db.ExecContext(ctx, "CREATE INDEX IF NOT EXISTS idx_rc_book_id ON revision_cards(book_id);")
	return nil
}
