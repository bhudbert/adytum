package domain

import (
	"time"

	agendadomain "adytum/internal/core/agenda/domain"
	documentsdomain "adytum/internal/core/documents/domain"
	knowledgedomain "adytum/internal/core/knowledge/domain"
	notesdomain "adytum/internal/core/notes/domain"
	practicaldomain "adytum/internal/core/practical/domain"
	projectsdomain "adytum/internal/core/projects/domain"
	classificationdomain "adytum/internal/shared/classification/domain"
	contactsdomain "adytum/internal/shared/contacts/domain"
)

type EntityTagAssociationSync struct {
	EntityType string    `json:"entity_type"`
	EntityID   int64     `json:"entity_id"`
	TagID      int64     `json:"tag_id"`
	CreatedAt  time.Time `json:"created_at"`
}

type TimeBlockPersonSync struct {
	TimeBlockID int64 `json:"time_block_id"`
	PersonID    int64 `json:"person_id"`
}

type KnowledgeEntryTagSync struct {
	EntryID   string    `json:"entry_id"`
	TagID     int64     `json:"tag_id"`
	CreatedAt time.Time `json:"created_at"`
}

type SyncPayload struct {
	Timestamp             time.Time                               `json:"timestamp"`
	ClientID              string                                  `json:"client_id,omitempty"`
	MetadataTypes         []classificationdomain.MetadataType     `json:"metadata_types,omitempty"`
	MetadataCategories    []classificationdomain.MetadataCategory `json:"metadata_categories,omitempty"`
	CategoryFields        []classificationdomain.FieldDefinition  `json:"category_fields,omitempty"`
	MetadataTags          []classificationdomain.MetadataTag      `json:"metadata_tags,omitempty"`
	EntityTagAssociations []EntityTagAssociationSync              `json:"entity_tag_associations,omitempty"`
	Organizations         []contactsdomain.Organization           `json:"organizations,omitempty"`
	Persons               []contactsdomain.Person                 `json:"persons,omitempty"`
	Projects              []projectsdomain.Project                `json:"projects,omitempty"`
	Tasks                 []projectsdomain.Task                   `json:"tasks,omitempty"`
	TimeBlocks            []agendadomain.TimeBlock                `json:"time_blocks,omitempty"`
	TimeBlockPersons      []TimeBlockPersonSync                   `json:"time_block_persons,omitempty"`
	Notes                 []notesdomain.KnowledgeEntry            `json:"notes,omitempty"`
	NotePropertyValues    []notesdomain.EntryPropertyValue        `json:"note_property_values,omitempty"`
	NoteLinks             []notesdomain.KnowledgeLink             `json:"note_links,omitempty"`
	KnowledgeDomains      []knowledgedomain.KnowledgeDomain       `json:"knowledge_domains,omitempty"`
	KnowledgeEntries      []knowledgedomain.KnowledgeEntry        `json:"knowledge_entries,omitempty"`
	KnowledgeHierarchies  []knowledgedomain.KnowledgeHierarchy    `json:"knowledge_hierarchies,omitempty"`
	KnowledgeEntryTags    []KnowledgeEntryTagSync                 `json:"knowledge_entry_tags,omitempty"`
	ShoppingItems         []practicaldomain.ShoppingItem          `json:"shopping_items,omitempty"`
	ShoppingRuns          []practicaldomain.ShoppingRun           `json:"shopping_runs,omitempty"`
	ShoppingRunItems      []practicaldomain.ShoppingRunItem       `json:"shopping_run_items,omitempty"`
	Documents             []documentsdomain.Document              `json:"documents,omitempty"`
	DocumentVariants      []documentsdomain.DocumentVariant       `json:"document_variants,omitempty"`
	Galleries             []documentsdomain.Gallery               `json:"galleries,omitempty"`
	MusicAlbums           []documentsdomain.MusicAlbum            `json:"music_albums,omitempty"`
	AudioTracks           []documentsdomain.AudioTrack            `json:"audio_tracks,omitempty"`
	EntryAudioAttachments []documentsdomain.EntryAudioAttachment  `json:"entry_audio_attachments,omitempty"`
}

func (p *SyncPayload) TotalItemsCount() int {
	if p == nil {
		return 0
	}
	return len(p.MetadataTypes) +
		len(p.MetadataCategories) +
		len(p.CategoryFields) +
		len(p.MetadataTags) +
		len(p.EntityTagAssociations) +
		len(p.Organizations) +
		len(p.Persons) +
		len(p.Projects) +
		len(p.Tasks) +
		len(p.TimeBlocks) +
		len(p.TimeBlockPersons) +
		len(p.Notes) +
		len(p.NotePropertyValues) +
		len(p.NoteLinks) +
		len(p.KnowledgeDomains) +
		len(p.KnowledgeEntries) +
		len(p.KnowledgeHierarchies) +
		len(p.KnowledgeEntryTags) +
		len(p.ShoppingItems) +
		len(p.ShoppingRuns) +
		len(p.ShoppingRunItems) +
		len(p.Documents) +
		len(p.DocumentVariants) +
		len(p.Galleries) +
		len(p.MusicAlbums) +
		len(p.AudioTracks) +
		len(p.EntryAudioAttachments)
}
