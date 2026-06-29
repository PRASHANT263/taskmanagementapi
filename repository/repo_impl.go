package repository

import (
	"sync"
	"taskmanager/models"
)

// InMemoryTaskRepository stores tasks in a plain map
type InMemoryTaskRepository struct {
	mu    sync.RWMutex
	tasks map[string]*models.Task
}

func (r *InMemoryTaskRepository) CreateTask(task *models.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tasks[task.Id] = task
	return nil
}

func (r *InMemoryTaskRepository) GetTask(id string) (*models.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	task, exists := r.tasks[id]
	if !exists {
		return nil, models.ErrTaskNotFound
	}
	return task, nil
}

func (r *InMemoryTaskRepository) UpdateTask(task *models.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.tasks[task.Id]; !exists {
		return models.ErrTaskNotFound
	}
	r.tasks[task.Id] = task
	return nil
}

func (r *InMemoryTaskRepository) DeleteTask(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.tasks[id]; !exists {
		return models.ErrTaskNotFound
	}
	delete(r.tasks, id)
	return nil
}

func (r *InMemoryTaskRepository) ListTasks() ([]*models.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	tasks := make([]*models.Task, 0, len(r.tasks))
	for _, task := range r.tasks {
		tasks = append(tasks, task)
	}
	return tasks, nil
}
