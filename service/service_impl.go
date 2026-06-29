package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"taskmanager/models"
	"taskmanager/repository"
	"time"
)

type TaskService struct {
	taskRepository repository.TaskRepository
	idCounter      atomic.Uint64
}

func (s *TaskService) CreateTask(ctx context.Context, req *models.CreateTaskRequest) (*models.Task, error) {
	if req == nil {
		return nil, errors.New("request body is required")
	}

	title := strings.TrimSpace(req.Title)
	dueDate := strings.TrimSpace(req.DueDate)
	if title == "" {
		return nil, errors.New("title is required")
	}
	if dueDate == "" {
		return nil, errors.New("due_date is required")
	}
	dueDate, err := validateDueDate(dueDate)
	if err != nil {
		return nil, err
	}

	status, err := normalizeStatus(req.Status)
	if err != nil {
		return nil, err
	}

	task := &models.Task{
		Id:          generateTaskID(&s.idCounter),
		Title:       title,
		Description: strings.TrimSpace(req.Description),
		Status:      status,
		DueDate:     dueDate,
	}

	if err := s.taskRepository.CreateTask(task); err != nil {
		return nil, err
	}
	return task, nil
}

func (s *TaskService) GetTask(ctx context.Context, id string) (*models.Task, error) {
	return s.taskRepository.GetTask(id)
}

func (s *TaskService) UpdateTask(ctx context.Context, id string, req *models.UpdateTaskRequest) (*models.Task, error) {
	if req == nil {
		return nil, errors.New("request body is required")
	}

	task, err := s.taskRepository.GetTask(id)
	if err != nil {
		return nil, err
	}

	if req.Title != nil {
		task.Title = strings.TrimSpace(*req.Title)
	}
	if req.Description != nil {
		task.Description = strings.TrimSpace(*req.Description)
	}
	if req.Status != nil {
		status, err := normalizeStatus(*req.Status)
		if err != nil {
			return nil, err
		}
		task.Status = status
	}
	if req.DueDate != nil {
		validatedDueDate, err := validateDueDate(strings.TrimSpace(*req.DueDate))
		if err != nil {
			return nil, err
		}
		task.DueDate = validatedDueDate
	}

	if strings.TrimSpace(task.Title) == "" {
		return nil, errors.New("title is required")
	}
	if strings.TrimSpace(task.DueDate) == "" {
		return nil, errors.New("due_date is required")
	}

	if err := s.taskRepository.UpdateTask(task); err != nil {
		return nil, err
	}
	return task, nil
}

func (s *TaskService) DeleteTask(ctx context.Context, id string) error {
	return s.taskRepository.DeleteTask(id)
}

func (s *TaskService) ListTasks(ctx context.Context) ([]*models.Task, error) {
	return s.taskRepository.ListTasks()
}

func normalizeStatus(status string) (string, error) {
	switch strings.ToUpper(strings.TrimSpace(status)) {
	case "":
		return models.StatusPending, nil
	case models.StatusPending:
		return models.StatusPending, nil
	case models.StatusInProgress:
		return models.StatusInProgress, nil
	case models.StatusCompleted:
		return models.StatusCompleted, nil
	default:
		return "", fmt.Errorf("status must be one of: %s, %s, %s", models.StatusPending, models.StatusInProgress, models.StatusCompleted)
	}
}

func validateDueDate(dueDate string) (string, error) {
	trimmed := strings.TrimSpace(dueDate)
	if trimmed == "" {
		return "", errors.New("due_date is required")
	}
	return trimmed, nil
}

func generateTaskID(counter *atomic.Uint64) string {
	if counter == nil {
		return fmt.Sprintf("task-%d", time.Now().UnixNano())
	}
	return fmt.Sprintf("task-%d", counter.Add(1))
}
