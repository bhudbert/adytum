package application_test

import (
	"context"
	"testing"

	"adytum/internal/shared/classification/application"
	"adytum/internal/shared/classification/domain"
)

type mockFieldDefRepo struct {
	defs map[int64]domain.FieldDefinition
	seq  int64
}

func newMockFieldDefRepo() *mockFieldDefRepo {
	return &mockFieldDefRepo{defs: make(map[int64]domain.FieldDefinition)}
}

func (m *mockFieldDefRepo) Create(ctx context.Context, fd *domain.FieldDefinition) error {
	m.seq++
	fd.ID = m.seq
	m.defs[fd.ID] = *fd
	return nil
}

func (m *mockFieldDefRepo) Update(ctx context.Context, fd *domain.FieldDefinition) error {
	if _, ok := m.defs[fd.ID]; !ok {
		return domain.ErrFieldNotFound
	}
	m.defs[fd.ID] = *fd
	return nil
}

func (m *mockFieldDefRepo) Delete(ctx context.Context, id int64) error {
	delete(m.defs, id)
	return nil
}

func (m *mockFieldDefRepo) FindByID(ctx context.Context, id int64) (*domain.FieldDefinition, error) {
	fd, ok := m.defs[id]
	if !ok {
		return nil, domain.ErrFieldNotFound
	}
	return &fd, nil
}

func (m *mockFieldDefRepo) ListByCategoryID(ctx context.Context, categoryID int64) ([]domain.FieldDefinition, error) {
	var list []domain.FieldDefinition
	for _, fd := range m.defs {
		if fd.CategoryID == categoryID {
			list = append(list, fd)
		}
	}
	return list, nil
}

func (m *mockFieldDefRepo) Reorder(ctx context.Context, categoryID int64, fieldIDs []int64) error {
	for order, id := range fieldIDs {
		if fd, ok := m.defs[id]; ok && fd.CategoryID == categoryID {
			fd.DisplayOrder = order + 1
			m.defs[id] = fd
		}
	}
	return nil
}

func TestCategoryFieldService(t *testing.T) {
	ctx := context.Background()
	repo := newMockFieldDefRepo()
	svc := application.NewCategoryFieldService(repo)

	// 1. Create Field
	fd := &domain.FieldDefinition{
		CategoryID:   1,
		FieldKey:     "power_watts",
		Label:        "Puissance",
		FieldType:    domain.FieldTypeInt,
		DisplayOrder: 1,
	}
	if err := svc.CreateField(ctx, fd); err != nil {
		t.Fatalf("CreateField failed: %v", err)
	}
	if fd.ID == 0 {
		t.Fatalf("expected ID to be set")
	}

	// 2. Get Field
	got, err := svc.GetField(ctx, fd.ID)
	if err != nil {
		t.Fatalf("GetField failed: %v", err)
	}
	if got.FieldKey != "power_watts" {
		t.Errorf("expected field key 'power_watts', got %s", got.FieldKey)
	}

	// 3. Update Field
	got.Label = "Puissance (Watts)"
	if err := svc.UpdateField(ctx, got); err != nil {
		t.Fatalf("UpdateField failed: %v", err)
	}

	// 4. List by Category
	list, err := svc.ListFieldsByCategory(ctx, 1)
	if err != nil || len(list) != 1 {
		t.Fatalf("ListFieldsByCategory failed: %v, count: %d", err, len(list))
	}

	// 5. Reorder
	if err := svc.ReorderFields(ctx, 1, []int64{fd.ID}); err != nil {
		t.Fatalf("ReorderFields failed: %v", err)
	}

	// 6. Delete
	if err := svc.DeleteField(ctx, fd.ID); err != nil {
		t.Fatalf("DeleteField failed: %v", err)
	}
}
