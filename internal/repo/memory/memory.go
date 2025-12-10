package memory

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"website-availability-checker/internal/domain"
)

type Repository interface {
	CreatePending(links []string) (int, error)
	ProcessJob(id int, result map[string]string) error
	GetJobs(ids []int) ([]domain.Job, error)
	GetPendingJobs() []int
}

type MemoryRepository struct {
	mu       sync.RWMutex
	jobs     map[int]domain.Job
	filePath string
	nextID   int
}

func NewMemoryRepository(filepath string) *MemoryRepository {
	repo := &MemoryRepository{
		mu:       sync.RWMutex{},
		jobs:     make(map[int]domain.Job),
		filePath: filepath,
		nextID:   1,
	}
	repo.load()
	return repo
}

func (m *MemoryRepository) CreatePending(links []string) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	id := m.nextID
	m.jobs[id] = domain.Job{
		ID:     id,
		Status: domain.StatusPending,
		Links:  links,
	}
	m.nextID++

	if err := m.save(); err != nil {
		return 0, err
	}

	return id, nil
}

func (m *MemoryRepository) ProcessJob(id int, result map[string]string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	job, ok := m.jobs[id]
	if !ok {
		return errors.New("job not found")
	}

	job.Status = domain.StatusProcessed
	job.Result = result
	m.jobs[id] = job

	return m.save()
}

func (m *MemoryRepository) GetJobs(ids []int) ([]domain.Job, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	res := make([]domain.Job, 0)
	for _, id := range ids {
		job, ok := m.jobs[id]
		if !ok {
			return nil, errors.New("job not found")
		}
		res = append(res, job)
	}

	if len(res) == 0 {
		return nil, errors.New("no jobs found with these ids")
	}

	return res, nil
}

func (m *MemoryRepository) GetPendingJobs() []int {
	m.mu.RLock()
	defer m.mu.RUnlock()

	res := make([]int, 0)
	for id, job := range m.jobs {
		if job.Status == domain.StatusPending {
			res = append(res, id)
		}
	}

	return res
}

type data struct {
	NextID int                `json:"next_id"`
	Jobs   map[int]domain.Job `json:"jobs"`
}

func (m *MemoryRepository) save() error {
	d := data{NextID: m.nextID, Jobs: m.jobs}

	dir := filepath.Dir(m.filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	tmp := m.filePath + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(f)
	encoder.SetIndent("", "\t")
	if err = encoder.Encode(&d); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}

	return os.Rename(tmp, m.filePath)
}

func (m *MemoryRepository) load() {
	dt, err := os.ReadFile(m.filePath)
	if err != nil {
		return
	}

	var d data
	if err = json.Unmarshal(dt, &d); err != nil {
		return
	}

	if d.Jobs != nil {
		m.jobs = d.Jobs
	}
	if d.NextID > 0 {
		m.nextID = d.NextID
	} else {
		m.nextID = 1
	}
}
