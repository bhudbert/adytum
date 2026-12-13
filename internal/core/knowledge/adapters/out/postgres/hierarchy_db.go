package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"adytum/internal/core/knowledge/domain"
)

type KnowledgeHierarchyRepository struct {
	db *sql.DB
}

func NewKnowledgeHierarchyRepository(db *sql.DB) *KnowledgeHierarchyRepository {
	return &KnowledgeHierarchyRepository{db: db}
}

func (r *KnowledgeHierarchyRepository) AddChild(ctx context.Context, parentID, childID string, displayOrder int) error {
	if displayOrder <= 0 {
		var nextOrder int
		err := r.db.QueryRowContext(
			ctx,
			`SELECT COALESCE(MAX(display_order), 0) + 1 FROM knowledge_hierarchies WHERE parent_entry_id = $1`,
			parentID,
		).Scan(&nextOrder)
		if err != nil || nextOrder <= 0 {
			nextOrder = 1
		}
		displayOrder = nextOrder
	}

	const query = `
	INSERT INTO knowledge_hierarchies (parent_entry_id, parent_id, child_entry_id, display_order, created_at)
	VALUES ($1, $1, $2, $3, NOW())
	ON CONFLICT (parent_entry_id, child_entry_id) DO UPDATE
	SET parent_id = EXCLUDED.parent_id,
	    display_order = EXCLUDED.display_order;
	`
	if _, err := r.db.ExecContext(ctx, query, parentID, childID, displayOrder); err != nil {
		return fmt.Errorf("knowledge hierarchy add child postgres: %w", err)
	}
	return nil
}

func (r *KnowledgeHierarchyRepository) RemoveChild(ctx context.Context, parentID, childID string) error {
	const query = `
	DELETE FROM knowledge_hierarchies
	WHERE parent_entry_id = $1 AND child_entry_id = $2;
	`
	if _, err := r.db.ExecContext(ctx, query, parentID, childID); err != nil {
		return fmt.Errorf("knowledge hierarchy remove child postgres: %w", err)
	}
	return nil
}

func (r *KnowledgeHierarchyRepository) GetChildren(ctx context.Context, parentID string) ([]domain.KnowledgeHierarchy, error) {
	const query = `
	SELECT h.id, h.parent_entry_id, h.child_entry_id, h.display_order, h.created_at,
	       e.title AS child_title, e.entry_type AS child_type
	FROM knowledge_hierarchies h
	INNER JOIN knowledge_entries e ON e.id = h.child_entry_id
	WHERE h.parent_entry_id = $1 AND e.deleted_at IS NULL
	ORDER BY h.display_order ASC, h.id ASC;
	`
	rows, err := r.db.QueryContext(ctx, query, parentID)
	if err != nil {
		return nil, fmt.Errorf("knowledge hierarchy get children postgres: %w", err)
	}
	defer rows.Close()

	items := make([]domain.KnowledgeHierarchy, 0)
	for rows.Next() {
		var item domain.KnowledgeHierarchy
		var childType string
		if err := rows.Scan(
			&item.ID,
			&item.ParentEntryID,
			&item.ChildEntryID,
			&item.DisplayOrder,
			&item.CreatedAt,
			&item.ChildTitle,
			&childType,
		); err != nil {
			return nil, fmt.Errorf("scan knowledge hierarchy postgres: %w", err)
		}
		pID := item.ParentEntryID
		item.ParentID = &pID
		item.ChildType = domain.EntryType(childType)
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *KnowledgeHierarchyRepository) GetChildrenEntries(ctx context.Context, parentID string) ([]domain.KnowledgeEntry, error) {
	const query = `
	SELECT e.id, COALESCE(e.category_id, 0), e.type_id, COALESCE(e.status, 'DRAFT'), e.title, COALESCE(e.slug, ''), e.summary,
	       e.content_markdown, e.entry_type, e.is_published, e.created_at, e.updated_at, e.deleted_at,
	       COALESCE(c.name, '') AS category_name, COALESCE(t.name, '') AS type_name
	FROM knowledge_hierarchies h
	INNER JOIN knowledge_entries e ON e.id = h.child_entry_id
	LEFT JOIN metadata_categories c ON c.id = e.category_id
	LEFT JOIN metadata_types t ON t.id = e.type_id
	WHERE h.parent_entry_id = $1 AND e.deleted_at IS NULL
	ORDER BY h.display_order ASC, h.id ASC;
	`
	rows, err := r.db.QueryContext(ctx, query, parentID)
	if err != nil {
		return nil, fmt.Errorf("knowledge hierarchy get children entries postgres: %w", err)
	}
	defer rows.Close()

	items := make([]domain.KnowledgeEntry, 0)
	for rows.Next() {
		var entry domain.KnowledgeEntry
		var entryType, statusStr string
		if err := rows.Scan(
			&entry.ID,
			&entry.CategoryID,
			&entry.TypeID,
			&statusStr,
			&entry.Title,
			&entry.Slug,
			&entry.Summary,
			&entry.ContentMarkdown,
			&entryType,
			&entry.IsPublished,
			&entry.CreatedAt,
			&entry.UpdatedAt,
			&entry.DeletedAt,
			&entry.CategoryName,
			&entry.TypeName,
		); err != nil {
			return nil, fmt.Errorf("scan knowledge entry postgres: %w", err)
		}
		entry.EntryType = domain.EntryType(entryType)
		entry.Status = domain.EntryStatus(statusStr)
		items = append(items, entry)
	}
	return items, rows.Err()
}

func (r *KnowledgeHierarchyRepository) UpdateOrder(ctx context.Context, parentID, childID string, displayOrder int) error {
	const query = `
	UPDATE knowledge_hierarchies
	SET display_order = $3
	WHERE parent_entry_id = $1 AND child_entry_id = $2;
	`
	if _, err := r.db.ExecContext(ctx, query, parentID, childID, displayOrder); err != nil {
		return fmt.Errorf("knowledge hierarchy update order postgres: %w", err)
	}
	return nil
}

func (r *KnowledgeHierarchyRepository) ReorderChildren(ctx context.Context, parentID string, orderedIDs []string) error {
	if parentID == "" || len(orderedIDs) == 0 {
		return nil
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("knowledge hierarchy reorder begin tx: %w", err)
	}
	defer tx.Rollback()

	const query = `
	UPDATE knowledge_hierarchies
	SET display_order = $1
	WHERE parent_entry_id = $2 AND child_entry_id = $3;
	`
	stmt, err := tx.PrepareContext(ctx, query)
	if err != nil {
		return fmt.Errorf("knowledge hierarchy reorder prepare: %w", err)
	}
	defer stmt.Close()

	for i, childID := range orderedIDs {
		order := i + 1
		if _, err := stmt.ExecContext(ctx, order, parentID, childID); err != nil {
			return fmt.Errorf("knowledge hierarchy reorder exec child %s: %w", childID, err)
		}
	}

	return tx.Commit()
}

func (r *KnowledgeHierarchyRepository) MoveAndReorderNode(ctx context.Context, targetParentID, movedItemID string, orderedSiblingIDs []string) error {
	if targetParentID == "" || movedItemID == "" {
		return fmt.Errorf("knowledge hierarchy move node postgres: targetParentID and movedItemID are required")
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("knowledge hierarchy move node begin tx: %w", err)
	}
	defer tx.Rollback()

	// Update parent link for the moved item
	res, err := tx.ExecContext(ctx, `
		UPDATE knowledge_hierarchies
		SET parent_entry_id = $1, parent_id = $1
		WHERE child_entry_id = $2
	`, targetParentID, movedItemID)
	if err != nil {
		return fmt.Errorf("knowledge hierarchy move node update parent: %w", err)
	}
	if rows, rErr := res.RowsAffected(); rErr == nil && rows == 0 {
		if _, insErr := tx.ExecContext(ctx, `
			INSERT INTO knowledge_hierarchies (parent_entry_id, parent_id, child_entry_id, display_order, created_at)
			VALUES ($1, $1, $2, 0, NOW())
		`, targetParentID, movedItemID); insErr != nil {
			return fmt.Errorf("knowledge hierarchy move node insert parent: %w", insErr)
		}
	}

	// Update display_order (0, 1, 2...) for all siblings in the target container
	if len(orderedSiblingIDs) > 0 {
		stmt, err := tx.PrepareContext(ctx, `
			UPDATE knowledge_hierarchies
			SET display_order = $1
			WHERE parent_entry_id = $2 AND child_entry_id = $3
		`)
		if err != nil {
			return fmt.Errorf("knowledge hierarchy move node prepare order: %w", err)
		}
		defer stmt.Close()

		for idx, siblingID := range orderedSiblingIDs {
			if _, err := stmt.ExecContext(ctx, idx, targetParentID, siblingID); err != nil {
				return fmt.Errorf("knowledge hierarchy move node exec sibling %s: %w", siblingID, err)
			}
		}
	}

	return tx.Commit()
}

func (r *KnowledgeHierarchyRepository) GetParent(ctx context.Context, childID string) (*domain.KnowledgeHierarchy, error) {
	const query = `
	SELECT id, parent_entry_id, child_entry_id, display_order, created_at
	FROM knowledge_hierarchies
	WHERE child_entry_id = $1
	LIMIT 1;
	`
	item := &domain.KnowledgeHierarchy{}
	err := r.db.QueryRowContext(ctx, query, childID).Scan(
		&item.ID,
		&item.ParentEntryID,
		&item.ChildEntryID,
		&item.DisplayOrder,
		&item.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("knowledge hierarchy get parent postgres: %w", err)
	}
	return item, nil
}

func (r *KnowledgeHierarchyRepository) GetBookIDForEntry(ctx context.Context, entryID string) (string, error) {
	// Traversal up the hierarchy to find the root BOOK entry
	currentID := entryID
	for i := 0; i < 20; i++ {
		var entryType string
		err := r.db.QueryRowContext(ctx, "SELECT entry_type FROM knowledge_entries WHERE id = $1 AND deleted_at IS NULL", currentID).Scan(&entryType)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return "", domain.ErrNotFound
			}
			return "", err
		}
		if entryType == string(domain.EntryTypeBook) {
			return currentID, nil
		}

		parent, err := r.GetParent(ctx, currentID)
		if err != nil {
			return "", err
		}
		currentID = parent.ParentEntryID
	}
	return "", domain.ErrNotFound
}
