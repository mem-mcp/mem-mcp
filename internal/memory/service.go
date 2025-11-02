package memory

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

var (
	// ErrInvalidInput signals the caller provided data that cannot be processed.
	ErrInvalidInput = errors.New("invalid input")
)

// Service adds lightweight validation before delegating to the repository.
type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

type CreateMemoryInput struct {
	UserID   string                 `json:"user_id"`
	Title    string                 `json:"title"`
	Content  string                 `json:"content"`
	Metadata map[string]interface{} `json:"metadata"`
}

type ListMemoriesInput struct {
	UserID string `json:"user_id"`
	Limit  int    `json:"limit"`
	Offset int    `json:"offset"`
}

type SearchMemoriesInput struct {
	UserID string `json:"user_id"`
	Query  string `json:"query"`
	Limit  int    `json:"limit"`
}

type SearchMemoriesResult struct {
	Limit    int      `json:"limit"`
	Memories []Memory `json:"memories"`
}

type UpdateMemoryInput struct {
	ID       int64                   `json:"-"`
	UserID   string                  `json:"user_id"`
	Title    *string                 `json:"title"`
	Content  *string                 `json:"content"`
	Metadata *map[string]interface{} `json:"metadata"`
}

type DeleteMemoryInput struct {
	ID     int64  `json:"-"`
	UserID string `json:"user_id"`
}

func (s *Service) CreateMemory(ctx context.Context, input CreateMemoryInput) (Memory, error) {
	if err := validateUserID(input.UserID); err != nil {
		return Memory{}, err
	}
	content := strings.TrimSpace(input.Content)
	if content == "" {
		return Memory{}, fmt.Errorf("%w: content must not be empty", ErrInvalidInput)
	}

	memory, err := s.repo.Create(ctx, CreateParams{
		UserID:   strings.TrimSpace(input.UserID),
		Title:    strings.TrimSpace(input.Title),
		Content:  content,
		Metadata: input.Metadata,
	})
	if err != nil {
		return Memory{}, err
	}

	return memory, nil
}

func (s *Service) GetMemory(ctx context.Context, id int64, userID string) (Memory, error) {
	if err := validateUserID(userID); err != nil {
		return Memory{}, err
	}
	return s.repo.Get(ctx, id, strings.TrimSpace(userID))
}

func (s *Service) ListMemories(ctx context.Context, input ListMemoriesInput) ([]Memory, error) {
	if err := validateUserID(input.UserID); err != nil {
		return nil, err
	}
	return s.repo.ListByUser(ctx, strings.TrimSpace(input.UserID), input.Limit, input.Offset)
}

func (s *Service) SearchMemories(ctx context.Context, input SearchMemoriesInput) (SearchMemoriesResult, error) {
	if err := validateUserID(input.UserID); err != nil {
		return SearchMemoriesResult{}, err
	}

	query := strings.TrimSpace(input.Query)
	if query == "" {
		return SearchMemoriesResult{}, fmt.Errorf("%w: query must not be empty", ErrInvalidInput)
	}

	limit := input.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 200 {
		limit = 200
	}

	memories, err := s.repo.Search(ctx, strings.TrimSpace(input.UserID), query, limit)
	if err != nil {
		return SearchMemoriesResult{}, err
	}

	return SearchMemoriesResult{
		Limit:    limit,
		Memories: memories,
	}, nil
}

func (s *Service) UpdateMemory(ctx context.Context, input UpdateMemoryInput) (Memory, error) {
	if err := validateUserID(input.UserID); err != nil {
		return Memory{}, err
	}

	content, err := sanitizeContentPointer(input.Content)
	if err != nil {
		return Memory{}, err
	}

	return s.repo.Update(ctx, UpdateParams{
		ID:       input.ID,
		UserID:   strings.TrimSpace(input.UserID),
		Title:    sanitizeTitlePointer(input.Title),
		Content:  content,
		Metadata: input.Metadata,
	})
}

func (s *Service) DeleteMemory(ctx context.Context, input DeleteMemoryInput) error {
	if err := validateUserID(input.UserID); err != nil {
		return err
	}
	return s.repo.Delete(ctx, input.ID, strings.TrimSpace(input.UserID))
}

func validateUserID(userID string) error {
	if strings.TrimSpace(userID) == "" {
		return fmt.Errorf("%w: user_id must not be empty", ErrInvalidInput)
	}
	return nil
}

func sanitizeTitlePointer(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func sanitizeContentPointer(value *string) (*string, error) {
	if value == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil, fmt.Errorf("%w: content must not be empty", ErrInvalidInput)
	}
	return &trimmed, nil
}
