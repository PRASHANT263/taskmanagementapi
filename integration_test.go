package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"taskmanager/gateway"
	"taskmanager/models"
	"taskmanager/repository"
	"taskmanager/service"

	"github.com/gin-gonic/gin"
)

func TestTaskEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := repository.NewInMemoryTaskRepository()
	taskService := service.NewTaskService(repo)
	handler := gateway.NewTaskHandler(taskService)
	router := gin.New()
	handler.RegisterRoutes(router)

	createReq := bytes.NewBufferString(`{"title":"Write report","description":"Quarterly","status":"PENDING","due_date":"2026-07-01"}`)
	createResp := httptest.NewRecorder()
	createHTTPReq := httptest.NewRequest(http.MethodPost, "/tasks", createReq)
	createHTTPReq.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(createResp, createHTTPReq)
	if createResp.Code != http.StatusCreated {
		t.Fatalf("create task returned %d, want %d", createResp.Code, http.StatusCreated)
	}

	listResp := httptest.NewRecorder()
	listHTTPReq := httptest.NewRequest(http.MethodGet, "/tasks", nil)
	router.ServeHTTP(listResp, listHTTPReq)
	if listResp.Code != http.StatusOK {
		t.Fatalf("list tasks returned %d, want %d", listResp.Code, http.StatusOK)
	}

	getResp := httptest.NewRecorder()
	getHTTPReq := httptest.NewRequest(http.MethodGet, "/tasks/task-1", nil)
	router.ServeHTTP(getResp, getHTTPReq)
	if getResp.Code != http.StatusOK {
		t.Fatalf("get task returned %d, want %d", getResp.Code, http.StatusOK)
	}

	updateReq := bytes.NewBufferString(`{"title":"Updated report"}`)
	updateResp := httptest.NewRecorder()
	updateHTTPReq := httptest.NewRequest(http.MethodPut, "/tasks/task-1", updateReq)
	updateHTTPReq.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(updateResp, updateHTTPReq)
	if updateResp.Code != http.StatusOK {
		t.Fatalf("update task returned %d, want %d", updateResp.Code, http.StatusOK)
	}

	deleteResp := httptest.NewRecorder()
	deleteHTTPReq := httptest.NewRequest(http.MethodDelete, "/tasks/task-1", nil)
	router.ServeHTTP(deleteResp, deleteHTTPReq)
	if deleteResp.Code != http.StatusNoContent {
		t.Fatalf("delete task returned %d, want %d", deleteResp.Code, http.StatusNoContent)
	}
}

func TestListTasksIgnoresQueryFiltersAndAllowsPastDueDate(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := repository.NewInMemoryTaskRepository()
	taskService := service.NewTaskService(repo)
	handler := gateway.NewTaskHandler(taskService)
	router := gin.New()
	handler.RegisterRoutes(router)

	pastDateReq := bytes.NewBufferString(`{"title":"Past task","description":"Old","status":"PENDING","due_date":"2020-01-01"}`)
	pastDateResp := httptest.NewRecorder()
	pastDateHTTPReq := httptest.NewRequest(http.MethodPost, "/tasks", pastDateReq)
	pastDateHTTPReq.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(pastDateResp, pastDateHTTPReq)
	if pastDateResp.Code != http.StatusCreated {
		t.Fatalf("create task with past due date returned %d, want %d", pastDateResp.Code, http.StatusCreated)
	}

	secondReq := bytes.NewBufferString(`{"title":"Second task","description":"Another","status":"DONE","due_date":"2026-07-02"}`)
	secondResp := httptest.NewRecorder()
	secondHTTPReq := httptest.NewRequest(http.MethodPost, "/tasks", secondReq)
	secondHTTPReq.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(secondResp, secondHTTPReq)
	if secondResp.Code != http.StatusCreated {
		t.Fatalf("create second task returned %d, want %d", secondResp.Code, http.StatusCreated)
	}

	listResp := httptest.NewRecorder()
	listHTTPReq := httptest.NewRequest(http.MethodGet, "/tasks?status=PENDING&page=2&page_size=1", nil)
	router.ServeHTTP(listResp, listHTTPReq)
	if listResp.Code != http.StatusOK {
		t.Fatalf("list tasks returned %d, want %d", listResp.Code, http.StatusOK)
	}

	var tasks []*models.Task
	if err := json.Unmarshal(listResp.Body.Bytes(), &tasks); err != nil {
		t.Fatalf("decode list response: %v", err)
	}
	if len(tasks) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(tasks))
	}

	seenTitles := map[string]bool{}
	for _, task := range tasks {
		seenTitles[task.Title] = true
	}
	if !seenTitles["Past task"] || !seenTitles["Second task"] {
		t.Fatalf("expected both tasks to be returned, got %#v", seenTitles)
	}
}
