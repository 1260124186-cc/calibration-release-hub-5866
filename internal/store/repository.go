package store

import (
	"context"
	"sync"

	"calibration-release-hub/internal/domain"
)

type Repository struct {
	mu           sync.RWMutex
	calibrations map[string]domain.Calibration
	events       map[string][]domain.Event
	sequence     map[string]int
	version      int
}

func NewRepository() *Repository {
	return &Repository{calibrations: make(map[string]domain.Calibration), events: make(map[string][]domain.Event), sequence: make(map[string]int), version: 1}
}

func (repository *Repository) WithWrite(fn func(*Repository) error) error {
	repository.mu.Lock()
	defer repository.mu.Unlock()
	return fn(repository)
}

func (repository *Repository) WithWriteContext(ctx context.Context, fn func(*Repository) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return repository.WithWrite(fn)
}

func (repository *Repository) WithRead(fn func(*Repository)) {
	repository.mu.RLock()
	defer repository.mu.RUnlock()
	fn(repository)
}

func (repository *Repository) Version() int {
	return repository.version
}
