// Package main - Same package as our main application for testing
package main

// Import statements - Libraries needed for testing
import (
	"bytes"                // For creating byte buffers (to simulate request bodies)
    "encoding/json"        // For working with JSON data in tests
    "net/http"             // For HTTP constants and request creation
    "net/http/httptest"    // For testing HTTP handlers without starting real server
    "testing"              // Go's built-in testing framework
    "gorm.io/driver/sqlite" // SQLite driver for GORM
    "gorm.io/gorm"         // GORM ORM library
)

// TestGetTodos - Test function to verify our todo functionality works correctly
// t *testing.T - Go's testing framework object for reporting test results
func TestGetTodos(t *testing.T) {
	// Initialize test database - Use in-memory SQLite for testing
	var err error
	db, err = gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal("Failed to connect to test database:", err)
	}
	
	// Create the todos table for testing
	db.AutoMigrate(&Todo{})
	
	// Clear any existing data to start fresh
	db.Delete(&Todo{}, "1 = 1") // Delete all todos

	// PART 1: Test creating a new todo (POST request)
	// Create JSON data to send in request body
	body := bytes.NewBufferString(`{"task":"Test Task"}`)
	
	// Create a fake HTTP POST request with our JSON data
	req, _ := http.NewRequest(http.MethodPost, "/todos", body)
	
	// Create a fake response recorder to capture the handler's response
	w:= httptest.NewRecorder()
	
	// Call our addTodo function with the fake request and recorder
	addTodo(w, req)

	// Check if the POST request was successful (status code 200)
	if w.Code != http.StatusOK {
		// If not successful, fail the test immediately
		t.Fatalf("Expected status 200, got %d", w.Code)
	}
	
	// Parse the JSON response back into a Todo struct
	var todo Todo
	json.NewDecoder(w.Body).Decode(&todo)
	
	// Verify the task was saved correctly
	if todo.Task != "Test Task" {
		t.Errorf("Expected task to be 'Test Task', got %s", todo.Task)
	}

	// PART 2: Test retrieving all todos (GET request)
	// Create a fake HTTP GET request (no body needed for GET)
	req, _ = http.NewRequest(http.MethodGet, "/todos", nil)	
	
	// Create a new response recorder for this request
	w = httptest.NewRecorder()
	
	// Call our getTodos function
	getTodos(w, req)
	
	// Check if the GET request was successful
	if w.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d", w.Code)
	}
	
	// Parse the JSON response into a slice of todos
	var todos []Todo
	json.NewDecoder(w.Body).Decode(&todos)
	
	// Verify we got exactly 1 todo back (the one we created earlier)
	if len(todos) != 1 {
		t.Errorf("Expected 1 todo, got %d", len(todos))
	}
}