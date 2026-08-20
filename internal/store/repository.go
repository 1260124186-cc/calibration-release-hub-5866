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

// WithWrite 和 WithWorkflowWrite 执行的是写操作（修改 map、version），
// 必须使用写锁独占临界区，避免并发写入引发 data race 与 map 崩溃。
func (repository *Repository) WithWrite(fn func(*Repository) error) error {
	repository.mu.Lock()
	defer repository.mu.Unlock()
	return fn(repository)
}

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
