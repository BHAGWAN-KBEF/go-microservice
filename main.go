// Package main implements a RESTful Todo API microservice
// This service provides CRUD operations for managing todo items
// using SQLite database with GORM ORM and standard HTTP handlers
package main

import (
	"encoding/json" // JSON encoding/decoding for API responses
	"log"           // Logging functionality
	"net/http"      // HTTP server and client functionality
	"strconv"       // String conversion utilities
	"strings"       // String manipulation utilities

	"gorm.io/driver/sqlite" // SQLite database driver for GORM
	"gorm.io/gorm"          // GORM ORM library for database operations
)

// Todo represents a todo item in the system
// This struct is used for both database storage and JSON API responses
type Todo struct {
	ID   uint   `json:"id" gorm:"primaryKey"` // Unique identifier, auto-generated
	Task string `json:"task"`                 // The todo task description
}

// db is the global database connection instance
// Used by all handlers to interact with the SQLite database
var db *gorm.DB

// initDB initializes the SQLite database connection and performs migrations
// This function sets up the database schema and ensures the todos table exists
func initDB() {
	var err error
	// Open SQLite database connection with GORM
	db, err = gorm.Open(sqlite.Open("todos.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect database:", err)
	}
	// Auto-migrate the Todo struct to create/update database schema
	db.AutoMigrate(&Todo{})
}

// HTTP Handlers for Todo API endpoints

// getTodos handles GET /todos - retrieves all todo items
// Returns a JSON array of all todos in the database
func getTodos(w http.ResponseWriter, _ *http.Request) {
	log.Println("GET /todos called")
	
	var todos []Todo
	// Retrieve all todos from database
	db.Find(&todos)
	
	// Set response headers and encode todos as JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(todos)
}

// addTodo handles POST /todos - creates a new todo item
// Expects JSON payload with 'task' field in request body
// Returns the created todo with auto-generated ID
func addTodo(w http.ResponseWriter, r *http.Request) {
	log.Println("POST /todos called")
	
	var newTodo Todo
	// Decode JSON request body into Todo struct
	if err := json.NewDecoder(r.Body).Decode(&newTodo); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	
	// Save new todo to database (ID will be auto-generated)
	db.Create(&newTodo)
	
	// Return created todo as JSON response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(newTodo)
}

// updateTodo handles PUT /todos/{id} - updates an existing todo item
// Expects JSON payload with 'task' field and todo ID in URL path
// Returns the updated todo or 404 if not found
func updateTodo(w http.ResponseWriter, r *http.Request, id uint) {
	var todo Todo
	// Find existing todo by ID
	if err := db.First(&todo, id).Error; err != nil {
		http.Error(w, "Todo not found", http.StatusNotFound)
		return
	}
	
	var updatedTodo Todo
	// Decode JSON request body for updated data
	if err := json.NewDecoder(r.Body).Decode(&updatedTodo); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	
	// Update todo task and save to database
	todo.Task = updatedTodo.Task
	db.Save(&todo)
	
	// Return updated todo as JSON response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(todo)
}

// deleteTodo handles DELETE /todos/{id} - removes a todo item
// Expects todo ID in URL path, returns 204 No Content on success
// Returns 404 if todo not found
func deleteTodo(w http.ResponseWriter, _ *http.Request, id uint) {
	// Delete todo from database by ID
	if err := db.Delete(&Todo{}, id).Error; err != nil {
		http.Error(w, "Todo not found", http.StatusNotFound)
		return
	}
	// Return 204 No Content status for successful deletion
	w.WriteHeader(http.StatusNoContent)
}

// main is the application entry point
// Sets up database, configures HTTP routes, and starts the server
func main() {
	// Initialize database connection and schema
	initDB()

	// Configure route handler for /todos endpoint
	// Supports GET (list todos) and POST (create todo) methods
	http.HandleFunc("/todos", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			getTodos(w, r)
		case http.MethodPost:
			addTodo(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Configure route handler for /todos/{id} endpoint
	// Supports PUT (update todo) and DELETE (remove todo) methods
	http.HandleFunc("/todos/", func(w http.ResponseWriter, r *http.Request) {
		// Extract todo ID from URL path
		idStr := strings.TrimPrefix(r.URL.Path, "/todos/")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}
		
		// Route to appropriate handler based on HTTP method
		switch r.Method {
		case http.MethodPut:
			updateTodo(w, r, uint(id))
		case http.MethodDelete:
			deleteTodo(w, r, uint(id))
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Start HTTP server on port 8080
	log.Println("Server is running on port 8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
