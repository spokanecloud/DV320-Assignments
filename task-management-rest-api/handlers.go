package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

// Task represents an individual task.
type Task struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Completed   bool   `json:"completed"`
}

// In-memory task storage.
var tasks = []Task{
	{
		ID:          1,
		Title:       "Learn Go",
		Description: "Study Go programming fundamentals",
		Completed:   false,
	},
	{
		ID:          2,
		Title:       "Learn HTTP Testing",
		Description: "Practice using httptest",
		Completed:   true,
	},
}

// GET /tasks
// Retrieve all tasks.
func GetTasks(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(tasks)
}

// GET /tasks/{id}
// Retrieve a specific task.
func GetTask(w http.ResponseWriter, r *http.Request) {

	idString := strings.TrimPrefix(r.URL.Path, "/tasks/")

	id, err := strconv.Atoi(idString)

	if err != nil {
		http.Error(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	for _, task := range tasks {

		if task.ID == id {

			w.Header().Set("Content-Type", "application/json")

			json.NewEncoder(w).Encode(task)

			return
		}
	}

	http.Error(w, "Task not found", http.StatusNotFound)
}

// POST /tasks
// Create a new task.
func CreateTask(w http.ResponseWriter, r *http.Request) {

	var newTask Task

	err := json.NewDecoder(r.Body).Decode(&newTask)

	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(newTask.Title) == "" {
		http.Error(w, "Task title is required", http.StatusBadRequest)
		return
	}

	newTask.ID = 1

	for _, task := range tasks {
		if task.ID >= newTask.ID {
			newTask.ID = task.ID + 1
		}
	}

	tasks = append(tasks, newTask)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(newTask)
}

// DELETE /tasks/{id}
// Delete a task.
func DeleteTask(w http.ResponseWriter, r *http.Request) {

	idString := strings.TrimPrefix(r.URL.Path, "/tasks/")

	id, err := strconv.Atoi(idString)

	if err != nil {
		http.Error(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	for i, task := range tasks {

		if task.ID == id {

			tasks = append(tasks[:i], tasks[i+1:]...)

			w.WriteHeader(http.StatusOK)

			w.Write([]byte("Task deleted successfully"))

			return
		}
	}

	http.Error(w, "Task not found", http.StatusNotFound)
}
