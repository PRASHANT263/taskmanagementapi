package service

import (
	"context"

	"taskmanager/models"
	"taskmanager/repository"
)

func NewTaskService(taskRepository repository.TaskRepository) *TaskService {
	return &TaskService{taskRepository: taskRepository}
}

type TaskServiceInterface interface {
	CreateTask(ctx context.Context, req *models.CreateTaskRequest) (*models.Task, error)
	GetTask(ctx context.Context, id string) (*models.Task, error)
	UpdateTask(ctx context.Context, id string, req *models.UpdateTaskRequest) (*models.Task, error)
	DeleteTask(ctx context.Context, id string) error
	ListTasks(ctx context.Context) ([]*models.Task, error)
}
