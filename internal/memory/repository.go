package memory

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jmoiron/sqlx"
)

// Repository encapsulates SQL access for memory records.
type Repository struct {
	db *sqlx.DB
}

// NewRepository constructs a Repository backed by sqlx.
func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{db: db}
}

type CreateParams struct {
	UserID   string
	Title    string
	Content  string
	Metadata map[string]interface{}
}

type UpdateParams struct {
	ID       int64
	UserID   string
	Title    *string
	Content  *string
	Metadata *map[string]interface{}
}

func (r *Repository) Create(ctx context.Context, params CreateParams) (Memory, error) {
	metaJSON, err := metadataToJSONB(params.Metadata)
	if err != nil {
		return Memory{}, fmt.Errorf("encode metadata: %w", err)
	}

	row := r.db.QueryRowContext(ctx, `
		INSERT INTO memories (user_id, title, content, metadata)
		VALUES ($1, NULLIF($2, ''), $3, $4::jsonb)
		RETURNING id, user_id, title, content, metadata, created_at, updated_at
	`, params.UserID, params.Title, params.Content, string(metaJSON))

	memory, err := scanMemory(row)
	if err != nil {
		return Memory{}, fmt.Errorf("insert memory: %w", err)
	}

	return memory, nil
}

func (r *Repository) Get(ctx context.Context, id int64, userID string) (Memory, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, user_id, title, content, metadata, created_at, updated_at
		FROM memories
		WHERE id = $1 AND user_id = $2
	`, id, userID)

	memory, err := scanMemory(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Memory{}, ErrNotFound
	}
	if err != nil {
		return Memory{}, fmt.Errorf("select memory: %w", err)
	}

	return memory, nil
}

func (r *Repository) ListByUser(ctx context.Context, userID string, limit, offset int) ([]Memory, error) {
	if limit <= 0 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT id, user_id, title, content, metadata, created_at, updated_at
		FROM memories
		WHERE user_id = $1
		ORDER BY updated_at DESC
		LIMIT $2 OFFSET $3
	`, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("query user memories: %w", err)
	}
	defer rows.Close()

	memories := make([]Memory, 0)
	for rows.Next() {
		memory, scanErr := scanMemory(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("scan memory: %w", scanErr)
		}
		memories = append(memories, memory)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate memories: %w", err)
	}

	return memories, nil
}

func (r *Repository) Search(ctx context.Context, userID, query string, limit int) ([]Memory, error) {
	if limit <= 0 {
		limit = 20
	}

	likePattern := "%" + query + "%"

	rows, err := r.db.QueryContext(ctx, `
		SELECT id, user_id, title, content, metadata, created_at, updated_at
		FROM memories
		WHERE user_id = $1
		  AND (title ILIKE $2 OR content ILIKE $2)
		ORDER BY updated_at DESC
		LIMIT $3
	`, userID, likePattern, limit)
	if err != nil {
		return nil, fmt.Errorf("search user memories: %w", err)
	}
	defer rows.Close()

	memories := make([]Memory, 0)
	for rows.Next() {
		memory, scanErr := scanMemory(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("scan memory: %w", scanErr)
		}
		memories = append(memories, memory)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate memories: %w", err)
	}

	return memories, nil
}

func (r *Repository) Update(ctx context.Context, params UpdateParams) (Memory, error) {
	var metaValue interface{}
	if params.Metadata != nil {
		metaJSON, encodeErr := metadataToJSONB(*params.Metadata)
		if encodeErr != nil {
			return Memory{}, fmt.Errorf("encode metadata: %w", encodeErr)
		}
		metaValue = string(metaJSON)
	}

	titleValue := sql.NullString{}
	if params.Title != nil {
		titleValue.Valid = true
		titleValue.String = *params.Title
	}

	contentValue := sql.NullString{}
	if params.Content != nil {
		contentValue.Valid = true
		contentValue.String = *params.Content
	}

	row := r.db.QueryRowContext(ctx, `
		UPDATE memories
		SET
			title = COALESCE($3, title),
			content = COALESCE($4, content),
			metadata = COALESCE($5::jsonb, metadata),
			updated_at = NOW()
		WHERE id = $1 AND user_id = $2
		RETURNING id, user_id, title, content, metadata, created_at, updated_at
	`, params.ID, params.UserID, titleValue, contentValue, metaValue)

	memory, err := scanMemory(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Memory{}, ErrNotFound
	}
	if err != nil {
		return Memory{}, fmt.Errorf("update memory: %w", err)
	}

	return memory, nil
}

func (r *Repository) Delete(ctx context.Context, id int64, userID string) error {
	result, err := r.db.ExecContext(ctx, `
		DELETE FROM memories
		WHERE id = $1 AND user_id = $2
	`, id, userID)
	if err != nil {
		return fmt.Errorf("delete memory: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete memory (rows affected): %w", err)
	}

	if rowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}
