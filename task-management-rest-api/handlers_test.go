package main

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

// Test retrieving all tasks.
func TestGetTasks(t *testing.T) {

	req := httptest.NewRequest(http.MethodGet, "/tasks", nil)

	recorder := httptest.NewRecorder()

	GetTasks(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", recorder.Code)
	}
}

// Test creating a task.
func TestCreateTask(t *testing.T) {

	body := `{"title":"Learn Go Testing","description":"Practice HTTP tests"}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/tasks",
		strings.NewReader(body),
	)

	recorder := httptest.NewRecorder()

	CreateTask(recorder, req)

	if recorder.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d", recorder.Code)
	}
}

// Test retrieving a specific task.
func TestGetTask(t *testing.T) {

	req := httptest.NewRequest(http.MethodGet, "/tasks/1", nil)

	recorder := httptest.NewRecorder()

	GetTask(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", recorder.Code)
	}
}

// Test deleting a task.
func TestDeleteTask(t *testing.T) {

	// Create a task specifically for this test.
	body := `{"title":"Temporary task"}`

	createReq := httptest.NewRequest(
		http.MethodPost,
		"/tasks",
		strings.NewReader(body),
	)

	createRecorder := httptest.NewRecorder()

	CreateTask(createRecorder, createReq)

	// Retrieve the newly created task ID.
	// For this introductory example, use the last task ID.
	taskID := tasks[len(tasks)-1].ID

	req := httptest.NewRequest(
		http.MethodDelete,
		"/tasks/"+strconv.Itoa(taskID),
		nil,
	)

	recorder := httptest.NewRecorder()

	DeleteTask(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", recorder.Code)
	}
}
