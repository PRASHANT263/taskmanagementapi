package main

import (
	"taskmanager/gateway"
	"taskmanager/repository"
	"taskmanager/service"

	"github.com/gin-gonic/gin"
)

func main() {
	repo := repository.NewInMemoryTaskRepository()
	taskService := service.NewTaskService(repo)
	taskHandler := gateway.NewTaskHandler(taskService)

	r := gin.Default()
	taskHandler.RegisterRoutes(r)

	r.Run(":8080")
}
