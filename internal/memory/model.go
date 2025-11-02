package memory

import (
	"database/sql"
	"encoding/json"
	"errors"
	"time"
)

// Memory represents a personal memory captured for a specific user.
type Memory struct {
	ID        int64                  `json:"id"`
	UserID    string                 `json:"user_id"`
	Title     string                 `json:"title,omitempty"`
	Content   string                 `json:"content"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt time.Time              `json:"created_at"`
	UpdatedAt time.Time              `json:"updated_at"`
}

var (
	ErrNotFound = errors.New("memory not found")
)

func metadataToJSONB(metadata map[string]interface{}) ([]byte, error) {
	if metadata == nil {
		return []byte("{}"), nil
	}
	return json.Marshal(metadata)
}

func scanMemory(row rowScanner) (Memory, error) {
	var (
		memory    Memory
		rawMeta   []byte
		titleNull sql.NullString
	)

	if err := row.Scan(
		&memory.ID,
		&memory.UserID,
		&titleNull,
		&memory.Content,
		&rawMeta,
		&memory.CreatedAt,
		&memory.UpdatedAt,
	); err != nil {
		return Memory{}, err
	}

	if titleNull.Valid {
		memory.Title = titleNull.String
	}

	if len(rawMeta) > 0 {
		if err := json.Unmarshal(rawMeta, &memory.Metadata); err != nil {
			return Memory{}, err
		}
	} else {
		memory.Metadata = map[string]interface{}{}
	}

	return memory, nil
}

type rowScanner interface {
	Scan(dest ...interface{}) error
}
