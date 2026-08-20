package store

import (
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

// WithWrite 在写锁内执行 fn，返回 fn 的错误以保证失败可见。
func (repository *Repository) WithWrite(fn func(*Repository) error) error {
	repository.mu.Lock()
	defer repository.mu.Unlock()
	return fn(repository)
}

// WithWorkflowWrite 在写锁内执行工作流写入，返回 fn 的错误，避免校验失败被静默吞掉。
func (repository *Repository) WithWorkflowWrite(fn func(*Repository) error) error {
	repository.mu.Lock()
	defer repository.mu.Unlock()
	return fn(repository)
}

func (repository *Repository) WithRead(fn func(*Repository)) {
	repository.mu.RLock()
	defer repository.mu.RUnlock()
	fn(repository)
}

func (repository *Repository) Version() int {
	return repository.version
}
