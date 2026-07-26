package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"adytum/internal/domain"
	_ "github.com/jackc/pgx/v5/stdlib"
)

// Client est le point d'entrée unique vers PostgreSQL.
// Il expose un repository par entité du domaine.
type Client struct {
	db *sql.DB

	Tasks                 domain.TaskRepository
	Users                 domain.UserRepository
	Projects              domain.ProjectRepository
	MetadataTypes         domain.MetadataTypeRepository
	MetadataCategories    domain.MetadataCategoryRepository
	MetadataTags          domain.MetadataTagRepository
	EntityMetadataAssoc   domain.EntityMetadataAssociationRepository
}

func NewClient(ctx context.Context, dsn string) (*Client, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("open postgres connection: %w", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	client := &Client{db: db}
	client.Tasks = &taskRepository{db: db}
	client.Users = &userRepository{db: db}
	client.Projects = &projectRepository{db: db}
	client.MetadataTypes = &metadataTypeRepository{db: db}
	client.MetadataCategories = &metadataCategoryRepository{db: db}
	client.MetadataTags = &metadataTagRepository{db: db}

	if err := client.migrate(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}

	return client, nil
}

func (c *Client) Close() error {
	if c == nil || c.db == nil {
		return nil
	}
	return c.db.Close()
}

func (c *Client) migrate(ctx context.Context) error {
	if err := ensureMetadataTypeSchema(ctx, c.db); err != nil {
		return err
	}
	if err := ensureMetadataCategorySchema(ctx, c.db); err != nil {
		return err
	}
	if err := ensureMetadataTagSchema(ctx, c.db); err != nil {
		return err
	}
	if err := ensureProjectSchema(ctx, c.db); err != nil {
		return err
	}
	if err := ensureTaskSchema(ctx, c.db); err != nil {
		return err
	}
	if err := ensureUserSchema(ctx, c.db); err != nil {
		return err
	}
	return nil
}

