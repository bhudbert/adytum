package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"adytum/internal/core/knowledge/domain"
	"adytum/internal/shared/sqlite"
)

type EntryPropertyValueRepository struct {
	db *sql.DB
}

func NewEntryPropertyValueRepository(db *sql.DB) *EntryPropertyValueRepository {
	return &EntryPropertyValueRepository{db: db}
}

func (r *EntryPropertyValueRepository) ListByEntryID(ctx context.Context, entryID int64) ([]domain.EntryPropertyValue, error) {
	const query = `
		SELECT pv.id, pv.entry_id, COALESCE(pv.field_definition_id, 0), pv.key, pv.value, pv.created_at, pv.updated_at,
		       COALESCE(fd.label, pv.key) AS label,
		       COALESCE(fd.data_type, fd.field_type, 'STRING') AS data_type,
		       COALESCE(fd.required, fd.is_required, 0) AS required,
		       COALESCE(fd.enum_options, '') AS enum_options
		FROM entry_property_values pv
		LEFT JOIN category_field_definitions fd ON fd.id = pv.field_definition_id
		WHERE pv.entry_id = ?
		ORDER BY COALESCE(fd.display_order, 999) ASC, pv.key ASC;
	`
	rows, err := r.db.QueryContext(ctx, query, entryID)
	if err != nil {
		return nil, fmt.Errorf("repo entry property values list sqlite: %w", err)
	}
	defer rows.Close()

	var props []domain.EntryPropertyValue
	for rows.Next() {
		var p domain.EntryPropertyValue
		var reqInt int
		var createdAt, updatedAt any
		if err := rows.Scan(
			&p.ID,
			&p.EntryID,
			&p.FieldDefinitionID,
			&p.Key,
			&p.Value,
			&createdAt,
			&updatedAt,
			&p.Label,
			&p.DataType,
			&reqInt,
			&p.EnumOptions,
		); err != nil {
			return nil, fmt.Errorf("repo entry property values scan sqlite: %w", err)
		}
		p.Required = reqInt == 1
		p.CreatedAt = sqlite.ParseTime(createdAt)
		p.UpdatedAt = sqlite.ParseTime(updatedAt)
		props = append(props, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repo entry property values rows sqlite: %w", err)
	}
	return props, nil
}

func (r *EntryPropertyValueRepository) GetByID(ctx context.Context, id int64) (*domain.EntryPropertyValue, error) {
	const query = `
		SELECT pv.id, pv.entry_id, COALESCE(pv.field_definition_id, 0), pv.key, pv.value, pv.created_at, pv.updated_at,
		       COALESCE(fd.label, pv.key) AS label,
		       COALESCE(fd.data_type, fd.field_type, 'STRING') AS data_type,
		       COALESCE(fd.required, fd.is_required, 0) AS required,
		       COALESCE(fd.enum_options, '') AS enum_options
		FROM entry_property_values pv
		LEFT JOIN category_field_definitions fd ON fd.id = pv.field_definition_id
		WHERE pv.id = ?;
	`
	p := &domain.EntryPropertyValue{}
	var reqInt int
	var createdAt, updatedAt any
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&p.ID,
		&p.EntryID,
		&p.FieldDefinitionID,
		&p.Key,
		&p.Value,
		&createdAt,
		&updatedAt,
		&p.Label,
		&p.DataType,
		&reqInt,
		&p.EnumOptions,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("repo entry property value get sqlite: not found: %w", sql.ErrNoRows)
		}
		return nil, fmt.Errorf("repo entry property value get sqlite: %w", err)
	}
	p.Required = reqInt == 1
	p.CreatedAt = sqlite.ParseTime(createdAt)
	p.UpdatedAt = sqlite.ParseTime(updatedAt)
	return p, nil
}

func (r *EntryPropertyValueRepository) Save(ctx context.Context, prop *domain.EntryPropertyValue) error {
	prop.Key = strings.TrimSpace(prop.Key)
	if prop.Key == "" {
		return fmt.Errorf("repo entry property value save sqlite: key is required")
	}

	const query = `
		INSERT INTO entry_property_values (entry_id, field_definition_id, key, value, created_at, updated_at)
		VALUES (?, NULLIF(?, 0), ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		ON CONFLICT (entry_id, key) DO UPDATE
		SET field_definition_id = excluded.field_definition_id,
		    value = excluded.value,
		    updated_at = CURRENT_TIMESTAMP
		RETURNING id, created_at, updated_at;
	`
	var createdAt, updatedAt any
	err := r.db.QueryRowContext(ctx, query, prop.EntryID, prop.FieldDefinitionID, prop.Key, prop.Value).
		Scan(&prop.ID, &createdAt, &updatedAt)
	if err != nil {
		return fmt.Errorf("repo entry property value save sqlite: %w", err)
	}
	prop.CreatedAt = sqlite.ParseTime(createdAt)
	prop.UpdatedAt = sqlite.ParseTime(updatedAt)
	return nil
}

func (r *EntryPropertyValueRepository) BatchSave(ctx context.Context, entryID int64, props []domain.EntryPropertyValue) error {
	for i := range props {
		props[i].EntryID = entryID
		if err := r.Save(ctx, &props[i]); err != nil {
			return err
		}
	}
	return nil
}

func (r *EntryPropertyValueRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM entry_property_values WHERE id = ?;`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("repo entry property value delete sqlite: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("repo entry property value delete rows sqlite: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("repo entry property value delete sqlite: not found: %w", sql.ErrNoRows)
	}
	return nil
}

func (r *EntryPropertyValueRepository) DeleteByEntryID(ctx context.Context, entryID int64) error {
	const query = `DELETE FROM entry_property_values WHERE entry_id = ?;`
	_, err := r.db.ExecContext(ctx, query, entryID)
	if err != nil {
		return fmt.Errorf("repo entry property value delete by entry sqlite: %w", err)
	}
	return nil
}
