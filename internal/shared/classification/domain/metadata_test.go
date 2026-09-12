package domain_test

import (
	"testing"

	classificationdomain "adytum/internal/shared/classification/domain"
)

func TestEntityTypesCompatibility(t *testing.T) {
	tests := []struct {
		name        string
		parentCSV   string
		childCSV    string
		expectedRes bool
	}{
		{
			name:        "Exact match single",
			parentCSV:   "knowledge",
			childCSV:    "knowledge",
			expectedRes: true,
		},
		{
			name:        "Parent has superset",
			parentCSV:   "tasks,projects,knowledge",
			childCSV:    "projects",
			expectedRes: true,
		},
		{
			name:        "Parent has superset multiple",
			parentCSV:   "tasks,projects,knowledge",
			childCSV:    "projects,tasks",
			expectedRes: true,
		},
		{
			name:        "Plural and singular normalization match",
			parentCSV:   "project,task",
			childCSV:    "projects,tasks",
			expectedRes: true,
		},
		{
			name:        "Completely disjoint: knowledge parent vs projects child",
			parentCSV:   "knowledge",
			childCSV:    "projects",
			expectedRes: false,
		},
		{
			name:        "Completely disjoint: projects parent vs knowledge child",
			parentCSV:   "projects",
			childCSV:    "knowledge",
			expectedRes: false,
		},
		{
			name:        "Child has an entity type not in parent",
			parentCSV:   "knowledge",
			childCSV:    "knowledge,projects",
			expectedRes: false,
		},
		{
			name:        "Empty child returns false",
			parentCSV:   "knowledge",
			childCSV:    "",
			expectedRes: false,
		},
		{
			name:        "Empty parent returns false",
			parentCSV:   "",
			childCSV:    "knowledge",
			expectedRes: false,
		},
		{
			name:        "Agenda and timeblock normalization",
			parentCSV:   "agenda",
			childCSV:    "timeblock",
			expectedRes: true,
		},
		{
			name:        "Organization and org normalization",
			parentCSV:   "organizations,tasks",
			childCSV:    "org",
			expectedRes: true,
		},
		{
			name:        "Note normalization",
			parentCSV:   "notes,projects",
			childCSV:    "note",
			expectedRes: true,
		},
		{
			name:        "Document and doc normalization",
			parentCSV:   "documents,knowledge",
			childCSV:    "doc",
			expectedRes: true,
		},
		{
			name:        "Organization parent vs Note child incompatible",
			parentCSV:   "organizations",
			childCSV:    "notes",
			expectedRes: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := classificationdomain.AreEntityTypesCompatible(tt.parentCSV, tt.childCSV)
			if res != tt.expectedRes {
				t.Errorf("AreEntityTypesCompatible(%q, %q) = %v; want %v", tt.parentCSV, tt.childCSV, res, tt.expectedRes)
			}
		})
	}
}
