package storage

import (
	"fmt"
	"netologia-http/internal/models"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Storage interface {
	List() []models.Task
	Create(task models.TaskCreate) (models.Task, error)
	Get(id string) (models.Task, bool)
	Update(id string, task models.TaskUpdate) (models.Task, error)
	Delete(id string) error
}

type storage struct {
	repository sync.Map
}

func NewStorage() Storage {
	return &storage{}
}

func (s *storage) List() []models.Task {
	tasks := make([]models.Task, 0)

	s.repository.Range(func(key, value any) bool {
		task, ok := value.(models.Task)
		if !ok {
			return true
		}
		tasks = append(tasks, task)
		return true
	})
	return tasks
}

func (s *storage) Create(task models.TaskCreate) (models.Task, error) {
	entity := models.Task{
		Title:     task.Title,
		Done:      task.Done,
		CreatedAt: time.Now().String(),
		ID:        uuid.New().String(),
	}

	s.repository.Store(entity.ID, entity)
	return entity, nil
}

func (s *storage) Get(id string) (models.Task, bool) {
	v, ok := s.repository.Load(id)
	if !ok {
		var zero models.Task
		return zero, false
	}
	task, ok := v.(models.Task)
	if !ok {
		var zero models.Task
		return zero, false
	}
	return task, true
}

func (s *storage) Update(id string, task models.TaskUpdate) (models.Task, error) {
	if existing, ok := s.repository.Load(id); !ok {
		return models.Task{}, fmt.Errorf("task with id %s not found", id)
	} else {
		entity := existing.(models.Task)
		entity.Title = task.Title
		entity.Done = task.Done
		s.repository.Store(entity.ID, entity)
		return entity, nil
	}
}

func (s *storage) Delete(id string) error {
	if _, ok := s.repository.Load(id); !ok {
		return fmt.Errorf("task with id %s not found", id)
	}

	s.repository.Delete(id)
	return nil
}
