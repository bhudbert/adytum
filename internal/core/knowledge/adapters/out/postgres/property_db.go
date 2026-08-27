package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"adytum/internal/core/knowledge/domain"
)

type EntryPropertyValueRepository struct {
	db *sql.DB
}

func NewEntryPropertyValueRepository(db *sql.DB) *EntryPropertyValueRepository {
	return &EntryPropertyValueRepository{db: db}
}

func (r *EntryPropertyValueRepository) ListByEntryID(ctx context.Context, entryID int64) ([]domain.EntryPropertyValue, error) {
	query := `
		SELECT pv.id, pv.entry_id, COALESCE(pv.field_definition_id, 0), pv.key, pv.value, pv.created_at, pv.updated_at,
		       COALESCE(fd.label, pv.key) AS label,
		       COALESCE(fd.data_type, 'STRING') AS data_type,
		       COALESCE(fd.required, false) AS required,
		       COALESCE(fd.enum_options, '') AS enum_options
		FROM entry_property_values pv
		LEFT JOIN category_field_definitions fd ON fd.id = pv.field_definition_id
		WHERE pv.entry_id = $1
		ORDER BY COALESCE(fd.display_order, 999) ASC, pv.key ASC
	`
	rows, err := r.db.QueryContext(ctx, query, entryID)
	if err != nil {
		return nil, fmt.Errorf("repo entry property values list: %w", err)
	}
	defer rows.Close()

	var props []domain.EntryPropertyValue
	for rows.Next() {
		var p domain.EntryPropertyValue
		if err := rows.Scan(
			&p.ID,
			&p.EntryID,
			&p.FieldDefinitionID,
			&p.Key,
			&p.Value,
			&p.CreatedAt,
			&p.UpdatedAt,
			&p.Label,
			&p.DataType,
			&p.Required,
			&p.EnumOptions,
		); err != nil {
			return nil, fmt.Errorf("repo entry property values scan: %w", err)
		}
		props = append(props, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repo entry property values rows: %w", err)
	}
	return props, nil
}

func (r *EntryPropertyValueRepository) GetByID(ctx context.Context, id int64) (*domain.EntryPropertyValue, error) {
	query := `
		SELECT pv.id, pv.entry_id, COALESCE(pv.field_definition_id, 0), pv.key, pv.value, pv.created_at, pv.updated_at,
		       COALESCE(fd.label, pv.key) AS label,
		       COALESCE(fd.data_type, 'STRING') AS data_type,
		       COALESCE(fd.required, false) AS required,
		       COALESCE(fd.enum_options, '') AS enum_options
		FROM entry_property_values pv
		LEFT JOIN category_field_definitions fd ON fd.id = pv.field_definition_id
		WHERE pv.id = $1
	`
	p := &domain.EntryPropertyValue{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&p.ID,
		&p.EntryID,
		&p.FieldDefinitionID,
		&p.Key,
		&p.Value,
		&p.CreatedAt,
		&p.UpdatedAt,
		&p.Label,
		&p.DataType,
		&p.Required,
		&p.EnumOptions,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("repo entry property value get: not found: %w", sql.ErrNoRows)
		}
		return nil, fmt.Errorf("repo entry property value get: %w", err)
	}
	return p, nil
}

func (r *EntryPropertyValueRepository) Save(ctx context.Context, prop *domain.EntryPropertyValue) error {
	prop.Key = strings.TrimSpace(prop.Key)
	if prop.Key == "" {
		return fmt.Errorf("repo entry property value save: key is required")
	}

	query := `
		INSERT INTO entry_property_values (entry_id, field_definition_id, key, value, created_at, updated_at)
		VALUES ($1, NULLIF($2, 0), $3, $4, NOW(), NOW())
		ON CONFLICT (entry_id, key) DO UPDATE
		SET field_definition_id = EXCLUDED.field_definition_id,
		    value = EXCLUDED.value,
		    updated_at = NOW()
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRowContext(ctx, query, prop.EntryID, prop.FieldDefinitionID, prop.Key, prop.Value).
		Scan(&prop.ID, &prop.CreatedAt, &prop.UpdatedAt)
	if err != nil {
		return fmt.Errorf("repo entry property value save: %w", err)
	}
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
	query := `DELETE FROM entry_property_values WHERE id = $1`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("repo entry property value delete: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("repo entry property value delete rows: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("repo entry property value delete: not found: %w", sql.ErrNoRows)
	}
	return nil
}

func (r *EntryPropertyValueRepository) DeleteByEntryID(ctx context.Context, entryID int64) error {
	query := `DELETE FROM entry_property_values WHERE entry_id = $1`
	_, err := r.db.ExecContext(ctx, query, entryID)
	if err != nil {
		return fmt.Errorf("repo entry property value delete by entry: %w", err)
	}
	return nil
}
