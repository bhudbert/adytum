package domain

import (
	"testing"
)

func TestKnowledgeEntry_Validate(t *testing.T) {
	tests := []struct {
		name    string
		entry   KnowledgeEntry
		wantErr bool
		wantStatus EntryStatus
	}{
		{
			name: "valid entry with default status",
			entry: KnowledgeEntry{
				Title:     "Manuel Go",
				EntryType: EntryTypeBook,
			},
			wantErr:    false,
			wantStatus: StatusDraft,
		},
		{
			name: "valid entry with explicit status",
			entry: KnowledgeEntry{
				Title:     "Manuel Go",
				EntryType: EntryTypeBook,
				Status:    StatusCompleted,
			},
			wantErr:    false,
			wantStatus: StatusCompleted,
		},
		{
			name: "empty title fails",
			entry: KnowledgeEntry{
				Title:     "   ",
				EntryType: EntryTypeBook,
			},
			wantErr: true,
		},
		{
			name: "invalid entry type fails",
			entry: KnowledgeEntry{
				Title:     "Manuel Go",
				EntryType: "UNKNOWN",
			},
			wantErr: true,
		},
		{
			name: "invalid status fails",
			entry: KnowledgeEntry{
				Title:     "Manuel Go",
				EntryType: EntryTypeBook,
				Status:    "INVALID",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.entry.Validate()
			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && tt.entry.Status != tt.wantStatus {
				t.Errorf("Validate() status = %v, wantStatus %v", tt.entry.Status, tt.wantStatus)
			}
		})
	}
}
